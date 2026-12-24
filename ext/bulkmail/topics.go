package bulkmail

import (
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strings"

	"ganigeorgiev.com/pocketbase/dbx"
	validation "ganigeorgiev.com/pocketbase/ozzo-validation/v4"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// Topics are what campaigns are about ("New speakers", "Announcements"). Every campaign that isn't transactional
// has one; its unsubscribe link removes the reader from that topic only, and the Manage link lets them pick from the
// topics they've had mail about ([BulkMail.TopicsFor]): one app's audiences never see each other's topics. Topics are records, so a rename is just an edit: campaigns and unsubscribes point at the id.
//
// An unsubscribe from a topic is a row in _bulkmail_unsubscribes. The `unsubscribed` suppression still exists and
// means every topic.

// bindTopicHooks keeps topics and per-topic unsubscribes consistent however they're edited (dashboard, records API,
// JS, migrations).
func (bm *BulkMail) bindTopicHooks(app core.App) {
	// a new topic goes to the end of the list
	app.OnRecordCreate(TopicsCollection).BindFunc(func(e *core.RecordEvent) error {
		if e.Record.GetInt("sort") == 0 {
			var n int
			_ = e.App.DB().Select("COALESCE(MAX(sort), 0)").From(TopicsCollection).Row(&n)
			e.Record.Set("sort", n+1)
		}
		return e.Next()
	})
	app.OnRecordValidate(TopicsCollection).BindFunc(func(e *core.RecordEvent) error {
		e.Record.Set("name", strings.TrimSpace(e.Record.GetString("name")))
		return e.Next()
	})
	// a topic campaigns still use can't go: their unsubscribe links would lose their meaning
	app.OnRecordDelete(TopicsCollection).BindFunc(func(e *core.RecordEvent) error {
		for _, use := range []struct{ table, what string }{{CampaignsCollection, "campaign(s)"}, {TemplatesCollection, "mail template(s)"}} {
			var n int
			if err := e.App.DB().Select("COUNT(*)").From(use.table).
				Where(dbx.HashExp{"topic": e.Record.Id}).Row(&n); err != nil {
				return err
			}
			if n > 0 {
				return fmt.Errorf("%d %s use the topic %q; give them another topic first", n, use.what, e.Record.GetString("name"))
			}
		}
		return e.Next()
	})
	app.OnRecordValidate(UnsubscribesCollection).BindFunc(func(e *core.RecordEvent) error {
		email := NormalizeEmail(e.Record.GetString("email"))
		if email == "" {
			return validation.Errors{"email": validation.NewError("validation_invalid_email", "Must be a valid email address.")}
		}
		e.Record.Set("email", email)
		return e.Next()
	})
	// a campaign or mail template is either transactional or about a topic, never both
	app.OnRecordValidate(CampaignsCollection, TemplatesCollection).BindFunc(func(e *core.RecordEvent) error {
		if e.Record.GetBool("transactional") {
			e.Record.Set("topic", "")
		}
		return e.Next()
	})
}

// Topics returns every topic in the order the Manage page shows them.
func (bm *BulkMail) Topics() ([]*core.Record, error) {
	return bm.app.FindRecordsByFilter(TopicsId, "", "sort,created", 0, 0)
}

// TopicsFor returns the topics email has received mail about, plus any it unsubscribed from (so it can opt back
// in), in the Manage page's order. A topic counts as received once a campaign or mail template about it was sent to
// the address (ledger status sent). These are the only topics the preferences page shows and saves, so the page
// never names another audience's topics.
func (bm *BulkMail) TopicsFor(email string) ([]*core.Record, error) {
	email = NormalizeEmail(email)
	recs := []*core.Record{}
	if email == "" {
		return recs, nil
	}
	err := bm.app.RecordQuery(TopicsId).AndWhere(dbx.NewExp(`id IN (
		SELECT c.topic FROM `+SendsCollection+` s JOIN `+CampaignsCollection+` c ON c.id = s.campaign
			WHERE s.email = {:email} AND s.status = {:sent} AND c.transactional = FALSE AND c.topic != ''
		UNION SELECT tp.topic FROM `+TemplateSendsCollection+` ts JOIN `+TemplatesCollection+` tp ON tp.id = ts.template
			WHERE ts.email = {:email} AND ts.status = {:sent} AND tp.transactional = FALSE AND tp.topic != ''
		UNION SELECT topic FROM `+UnsubscribesCollection+` WHERE email = {:email})`,
		dbx.Params{"email": email, "sent": SendSent})).OrderBy("sort", "created").All(&recs)
	return recs, err
}

// CreateTopic adds a topic at the end of the list.
func (bm *BulkMail) CreateTopic(name, description string) (*core.Record, error) {
	col, err := bm.app.FindCollectionByNameOrId(TopicsId)
	if err != nil {
		return nil, err
	}
	t := core.NewRecord(col)
	t.Set("name", name)
	t.Set("description", description)
	return t, bm.app.Save(t)
}

// campaignTopic is the topic id whose unsubscribes a campaign (or mail template) honors: none for a transactional one.
func campaignTopic(c *core.Record) string {
	if c.GetBool("transactional") {
		return ""
	}
	return c.GetString("topic")
}

// topicOf returns the topic record of a campaign or mail template (by id), or nil (transactional, no topic, or the
// topic is gone). Unsubscribe links and feedback name either by its id.
func (bm *BulkMail) topicOf(campaignId string) *core.Record {
	if campaignId == "" {
		return nil
	}
	c, err := bm.campaignOf(campaignId)
	if err != nil {
		if c, err = bm.app.FindRecordById(TemplatesId, campaignId); err != nil {
			return nil
		}
	}
	return bm.topicFor(c)
}

// topicFor returns the campaign's topic record, or nil.
func (bm *BulkMail) topicFor(c *core.Record) *core.Record {
	id := campaignTopic(c)
	if id == "" {
		return nil
	}
	t, err := bm.app.FindRecordById(TopicsId, id)
	if err != nil {
		return nil
	}
	return t
}

// IsUnsubscribedFrom reports whether email unsubscribed from the topic (not counting an unsubscribe from everything).
func (bm *BulkMail) IsUnsubscribedFrom(email, topicId string) (bool, error) {
	var n int
	err := bm.app.DB().Select("COUNT(*)").From(UnsubscribesCollection).
		Where(dbx.HashExp{"email": NormalizeEmail(email), "topic": topicId}).Row(&n)
	return n > 0, err
}

// UnsubscribedTopics returns the ids of the topics email unsubscribed from.
func (bm *BulkMail) UnsubscribedTopics(email string) ([]string, error) {
	ids := []string{}
	err := bm.app.DB().Select("topic").From(UnsubscribesCollection).
		Where(dbx.HashExp{"email": NormalizeEmail(email)}).Column(&ids)
	return ids, err
}

// unsubscribedSet is every address unsubscribed from the topic.
func (bm *BulkMail) unsubscribedSet(topicId string) (map[string]bool, error) {
	var emails []string
	if err := bm.app.DB().Select("email").From(UnsubscribesCollection).
		Where(dbx.HashExp{"topic": topicId}).Column(&emails); err != nil {
		return nil, err
	}
	set := make(map[string]bool, len(emails))
	for _, e := range emails {
		set[e] = true
	}
	return set, nil
}

// UnsubscribeFromTopic records that email doesn't want the topic's mail and fires OnUnsubscribe (with Topic set and
// no Suppression).
func (bm *BulkMail) UnsubscribeFromTopic(email, topicId, campaignId, source string) error {
	e := &SuppressEvent{App: bm.app, Email: NormalizeEmail(email), Reason: ReasonUnsubscribed, Source: source,
		CampaignId: campaignId, Topic: topicId}
	if e.Email == "" {
		return errors.New("invalid email")
	}
	return bm.OnUnsubscribe.Trigger(e, func(e *SuppressEvent) error {
		return bm.addTopicUnsubscribe(bm.app, e.Email, e.Topic, e.Source, e.CampaignId)
	})
}

func (bm *BulkMail) addTopicUnsubscribe(app core.App, email, topicId, source, campaignId string) error {
	if _, err := app.FindRecordById(TopicsId, topicId); err != nil {
		return fmt.Errorf("topic %q not found", topicId)
	}
	if yes, err := bm.IsUnsubscribedFrom(email, topicId); err != nil || yes {
		return err
	}
	col, err := app.FindCollectionByNameOrId(UnsubscribesId)
	if err != nil {
		return err
	}
	r := core.NewRecord(col)
	r.Set("email", email)
	r.Set("topic", topicId)
	r.Set("source", source)
	r.Set("campaign", campaignId)
	return app.Save(r)
}

// ResubscribeToTopic undoes an unsubscribe from one topic.
func (bm *BulkMail) ResubscribeToTopic(email, topicId string) error {
	_, err := bm.app.DB().Delete(UnsubscribesCollection,
		dbx.HashExp{"email": NormalizeEmail(email), "topic": topicId}).Execute()
	return err
}

// SetPreferences is the Manage page's Save: of the topics email can see there ([BulkMail.TopicsFor]), it gets
// exactly those in keep, and all says whether it's unsubscribed from everything. Topics it can't see are left as
// they are, whatever keep holds. The topic choices are stored either way, so unticking "everything" later brings them
// back as they were. All, or keeping no topic, is one suppression that also covers topics added later. Neither
// lifts a bounce, complaint or manual suppression; keeping a topic without all lifts an unsubscribe from everything.
func (bm *BulkMail) SetPreferences(email string, keep []string, all bool, source string) error {
	email = NormalizeEmail(email)
	if email == "" {
		return errors.New("invalid email")
	}
	topics, err := bm.TopicsFor(email)
	if err != nil {
		return err
	}
	kept := 0
	for _, t := range topics {
		if slices.Contains(keep, t.Id) {
			kept++
			if err := bm.ResubscribeToTopic(email, t.Id); err != nil {
				return err
			}
		} else if err := bm.UnsubscribeFromTopic(email, t.Id, "", source); err != nil {
			return err
		}
	}
	if all || (kept == 0 && len(topics) > 0) {
		return bm.unsubscribeFromAll(email, source)
	}
	if reason, err := bm.suppressionReason(email); err != nil {
		return err
	} else if reason == ReasonUnsubscribed {
		return bm.Unsuppress(email)
	}
	return nil
}

// unsubscribeFromAll is the preferences page's "Unsubscribe from everything": one suppression that also covers
// topics added later. An address already suppressed keeps its row: a bounce or complaint stays one, since those
// also stop transactional mail and an unsubscribe doesn't.
func (bm *BulkMail) unsubscribeFromAll(email, source string) error {
	if reason, err := bm.suppressionReason(email); err != nil || reason != "" {
		return err
	}
	return bm.Unsubscribe(email, "", source)
}

// resubscribeToAll lifts an unsubscribe from everything, leaving the topic choices as they were. A bounce, complaint
// or manual suppression stays.
func (bm *BulkMail) resubscribeToAll(email string) error {
	if reason, err := bm.suppressionReason(email); err != nil || reason != ReasonUnsubscribed {
		return err
	}
	return bm.Unsuppress(email)
}

// SettingsURL is the link to email's preferences page (the topics it has had mail about).
func (bm *BulkMail) SettingsURL(email string) string {
	return bm.apiBase() + managePath + "?t=" + url.QueryEscape(bm.UnsubscribeToken(email, ""))
}

var slugRe = regexp.MustCompile(`[^a-z0-9]+`)

// listID is the List-Id header for a topic's mail (RFC 2919): its name and a slug under the Application URL's host. It
// names the list and is never fetched, so it doesn't follow the API URL: readers' mail filters match on it.
func (bm *BulkMail) listID(topic *core.Record) string {
	host := "localhost"
	if u, err := url.Parse(bm.app.Settings().Meta.AppURL); err == nil && u.Hostname() != "" {
		host = u.Hostname()
	}
	slug := strings.Trim(slugRe.ReplaceAllString(strings.ToLower(topic.GetString("name")), "-"), "-")
	if slug == "" {
		slug = strings.ToLower(topic.Id)
	}
	name := strings.NewReplacer(`"`, "", "\r", "", "\n", "").Replace(topic.GetString("name"))
	return `"` + name + `" <` + slug + "." + host + ">"
}
