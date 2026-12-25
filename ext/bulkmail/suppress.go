package bulkmail

import (
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"errors"
	"net/url"
	"strings"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// IsSuppressed reports whether email may not receive campaign mail.
func (bm *BulkMail) IsSuppressed(email string) (bool, error) { return isSuppressed(bm.app, email) }

// isSuppressed, suppress, unsuppress and unsubscribe take the app to work with: a transaction's, to be part of it.
func isSuppressed(app core.App, email string) (bool, error) {
	e := NormalizeEmail(email)
	if e == "" {
		return false, nil
	}
	var n int
	err := app.DB().Select("COUNT(*)").From(SuppressionsCollection).Where(dbx.HashExp{"email": e}).Row(&n)
	return n > 0, err
}

// Suppress adds email to the suppression list (or updates its reason). It fires no hooks; the unsubscribe and
// feedback paths do.
func (bm *BulkMail) Suppress(email, reason, source, campaignId string) (*core.Record, error) {
	return suppress(bm.app, email, reason, source, campaignId)
}

func suppress(app core.App, email, reason, source, campaignId string) (*core.Record, error) {
	e := NormalizeEmail(email)
	if e == "" {
		return nil, errors.New("invalid email")
	}
	switch reason {
	case ReasonUnsubscribed, ReasonBounced, ReasonComplained, ReasonManual:
	default:
		return nil, errors.New("invalid reason")
	}
	rec, err := app.FindFirstRecordByData(SuppressionsId, "email", e)
	if err != nil {
		col, cerr := app.FindCollectionByNameOrId(SuppressionsId)
		if cerr != nil {
			return nil, cerr
		}
		rec = core.NewRecord(col)
		rec.Set("email", e)
	}
	rec.Set("reason", reason)
	rec.Set("source", source)
	rec.Set("campaign", campaignId)
	return rec, app.Save(rec)
}

// Unsuppress removes email from the suppression list.
func (bm *BulkMail) Unsuppress(email string) error { return unsuppress(bm.app, email) }

func unsuppress(app core.App, email string) error {
	rec, err := app.FindFirstRecordByData(SuppressionsId, "email", NormalizeEmail(email))
	if err != nil {
		return nil
	}
	return app.Delete(rec)
}

// Unsubscribe suppresses email and fires OnUnsubscribe (source: link, one-click, js, ...).
func (bm *BulkMail) Unsubscribe(email, campaignId, source string) error {
	return bm.unsubscribe(bm.app, email, campaignId, source)
}

func (bm *BulkMail) unsubscribe(app core.App, email, campaignId, source string) error {
	return suppressWithHook(app, bm.OnUnsubscribe, email, ReasonUnsubscribed, source, campaignId)
}

// Feedback records a provider's bounce or complaint and fires OnFeedback. A permanent bounce suppresses the address
// (and, with UnverifyOnBounce, unverifies its accounts). A complaint suppresses it too, or, with
// ComplaintUnsubscribesAll off, unsubscribes it from the complained-about campaign's topic only, when there is one.
func (bm *BulkMail) Feedback(email, reason, source, campaignId string) error {
	s, err := bm.Settings()
	if err != nil {
		return err
	}
	if reason == ReasonComplained && !s.ComplaintUnsubscribesAll {
		if topic := bm.topicOf(campaignId); topic != nil {
			e := &SuppressEvent{App: bm.app, Email: NormalizeEmail(email), Reason: reason, Source: source,
				CampaignId: campaignId, Topic: topic.Id}
			if e.Email == "" {
				return errors.New("invalid email")
			}
			if err := bm.OnFeedback.Trigger(e, func(e *SuppressEvent) error {
				return bm.addTopicUnsubscribe(bm.app, e.Email, e.Topic, complaintSource+e.Source, e.CampaignId)
			}); err != nil {
				return err
			}
			bm.complaintBrake(campaignId)
			return nil
		}
	}
	if err := suppressWithHook(bm.app, bm.OnFeedback, email, reason, source, campaignId); err != nil {
		return err
	}
	if reason == ReasonComplained && campaignId != "" {
		bm.complaintBrake(campaignId)
	}
	if reason == ReasonBounced && s.UnverifyOnBounce {
		return bm.unverify(email)
	}
	return nil
}

// complaintSource starts the source of a topic unsubscribe a complaint made, so the complaint brake counts it.
const complaintSource = "complaint:"

// unverify marks every account with this address unverified (superusers excepted): the address is dead until its
// owner confirms it again.
func (bm *BulkMail) unverify(email string) error {
	cols, err := bm.app.FindAllCollections(core.CollectionTypeAuth)
	if err != nil {
		return err
	}
	for _, col := range cols {
		if col.Name == core.CollectionNameSuperusers {
			continue
		}
		rec, err := bm.app.FindAuthRecordByEmail(col, email)
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			return err
		}
		if !rec.Verified() {
			continue
		}
		rec.SetVerified(false)
		if err := bm.app.Save(rec); err != nil {
			return err
		}
	}
	return nil
}

func suppressWithHook(app core.App, h interface {
	Trigger(*SuppressEvent, ...func(*SuppressEvent) error) error
}, email, reason, source, campaignId string) error {
	e := &SuppressEvent{App: app, Email: NormalizeEmail(email), Reason: reason, Source: source, CampaignId: campaignId}
	if e.Email == "" {
		return errors.New("invalid email")
	}
	return h.Trigger(e, func(e *SuppressEvent) error {
		rec, err := suppress(app, e.Email, e.Reason, e.Source, e.CampaignId)
		e.Suppression = rec
		return err
	})
}

// complaintBrake pauses a campaign (or mail template) when complaints pass 0.3% of its sends (and at least 3).
func (bm *BulkMail) complaintBrake(campaignId string) {
	if t, err := bm.app.FindRecordById(TemplatesId, campaignId); err == nil {
		bm.templateComplaintBrake(t)
		return
	}
	c, err := bm.campaignOf(campaignId)
	if err != nil {
		return
	}
	_, run, err := bm.campaignRun(c.Id)
	if err != nil || run == nil || run.GetString("status") != StatusSending {
		return
	}
	// complaints about any of the campaign's runs (mail sent before runs names the run's id) over all it has sent
	ids := []any{c.Id}
	if runs, err := bm.runsOf(c.Id); err == nil {
		for _, r := range runs {
			ids = append(ids, r.Id)
		}
	}
	var n, m int
	_ = bm.app.DB().Select("COUNT(*)").From(SuppressionsCollection).
		Where(dbx.In("campaign", ids...)).AndWhere(dbx.HashExp{"reason": ReasonComplained}).Row(&n)
	_ = bm.app.DB().Select("COUNT(*)").From(UnsubscribesCollection).
		Where(dbx.In("campaign", ids...)).AndWhere(dbx.Like("source", complaintSource).Match(false, true)).Row(&m)
	n += m
	sent := c.GetInt("sent")
	if n >= 3 && sent > 0 && float64(n)/float64(sent) > 0.003 {
		_ = bm.setStatus(run, StatusPaused, "Paused automatically: too many spam complaints.", StatusSending)
	}
}

// --- signed unsubscribe links ---------------------------------------------------------------------------------

// UnsubscribeToken signs (email, campaign) with the app's secret.
func (bm *BulkMail) UnsubscribeToken(email, campaignId string) string {
	s, err := bm.Settings()
	if err != nil {
		return ""
	}
	payload := NormalizeEmail(email) + "\n" + campaignId
	mac := hmac.New(sha256.New, []byte(s.Secret))
	mac.Write([]byte(payload))
	enc := base64.RawURLEncoding
	return enc.EncodeToString([]byte(payload)) + "." + enc.EncodeToString(mac.Sum(nil)[:16])
}

// UnsubscribeURL is the link put in every message and in List-Unsubscribe.
func (bm *BulkMail) UnsubscribeURL(email, campaignId string) string {
	return bm.apiBase() + unsubscribePath + "?t=" + url.QueryEscape(bm.UnsubscribeToken(email, campaignId))
}

// ParseUnsubscribeToken checks a token and returns what it was signed for.
func (bm *BulkMail) ParseUnsubscribeToken(token string) (email, campaignId string, err error) {
	p, sig, ok := strings.Cut(token, ".")
	if !ok {
		return "", "", errors.New("invalid link")
	}
	payload, err := base64.RawURLEncoding.DecodeString(p)
	if err != nil {
		return "", "", errors.New("invalid link")
	}
	email, campaignId, _ = strings.Cut(string(payload), "\n")
	if hmac.Equal([]byte(bm.UnsubscribeToken(email, campaignId)), []byte(p+"."+sig)) && NormalizeEmail(email) != "" {
		return email, campaignId, nil
	}
	return "", "", errors.New("invalid link")
}
