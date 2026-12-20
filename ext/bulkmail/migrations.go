package bulkmail

import (
	"fmt"
	"slices"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"pocketone.dev/ext/extkit"
)

// Migrations are the extension's native migrations, applied by [EnsureSchema] after it has made sure of the
// collections every version has (so on bootstrap, and in tests that call it), and recorded in extkit's
// _extension_migrations under "bulkmail".
//
//   - 0001_mail_templates creates _bulkmail_templates and _bulkmail_template_sends, turns every campaign with the old
//     status `template` (triggered campaigns) into a mail template with the same id, and drops the campaign fields
//     triggers used.
//   - 0002_runs gives every campaign that has sent (or is scheduled) its runs: each campaign record becomes a run
//     with the same id, its status, times and counters, and its ledger rows point at it. A repeating campaign's
//     series (each run was a campaign, linked by repeat_next) becomes one campaign, the first, holding the series'
//     latest content and all its runs. Then the ledger is unique per run and address, and repeat_next is dropped.
//   - 0003_sends_email indexes both ledgers by address, for the preferences page's topics ([BulkMail.TopicsFor]).
func Migrations() []extkit.Migration {
	return []extkit.Migration{
		{Name: "0001_mail_templates", Up: createMailTemplates, Down: dropMailTemplates},
		{Name: "0002_runs", Up: migrateRuns},
		{Name: "0003_sends_email", Up: indexSendsByEmail},
	}
}

func templatesCollection() *core.Collection {
	c := systemCollection(TemplatesCollection, TemplatesId)
	c.Fields.Add(
		&core.TextField{Id: "bmtp_name", Name: "name", Required: true, Max: 200,
			Help: "What code sends it by: $bulkmail.send(name, ...)."},
		&core.TextField{Id: "bmtp_subject", Name: "subject", Max: 500},
		&core.EditorField{Id: "bmtp_html", Name: "html", ConvertURLs: false},
		&core.TextField{Id: "bmtp_text", Name: "text", Help: "Optional plain text body; generated from html when empty."},
		&core.JSONField{Id: "bmtp_vars", Name: "vars", MaxSize: 1 << 16,
			Help: `Default {{name}} values: {"name":"value"}. A send's own vars override them.`},
		&core.BoolField{Id: "bmtp_transactional", Name: "transactional",
			Help: "An account notice, not marketing: no unsubscribe footer or List-Unsubscribe headers, and unsubscribed addresses still get it."},
		&core.RelationField{Id: "bmtp_topic", Name: "topic", CollectionId: TopicsId, MaxSelect: 1,
			Help: "What the mail is about. Its unsubscribe link removes the reader from this topic only. Empty when transactional."},
		&core.BoolField{Id: "bmtp_paused", Name: "paused", Help: "Sends queue and wait; unpausing sends them."},
		&core.TextField{Id: "bmtp_paused_reason", Name: "paused_reason", Max: 1000,
			Help: "Why it was paused automatically (failures or complaints)."},
	)
	c.Fields.Add(timestamps("bmtp")...)
	c.AddIndex("idx_bulkmail_templates_name", true, "name", "")
	return c
}

func templateSendsCollection() *core.Collection {
	c := systemCollection(TemplateSendsCollection, TemplateSendsId)
	c.Fields.Add(
		&core.RelationField{Id: "bmts_template", Name: "template", CollectionId: TemplatesId, MaxSelect: 1,
			Required: true, CascadeDelete: true},
		&core.TextField{Id: "bmts_key", Name: "key", Max: 300, Help: "Sends once per (template, key, address)."},
		&core.TextField{Id: "bmts_email", Name: "email", Required: true, Max: 320},
		&core.TextField{Id: "bmts_record", Name: "record", Max: 300,
			Help: "collection:id of the record it was sent to; {{record.*}} renders from it at send time."},
		&core.JSONField{Id: "bmts_vars", Name: "vars", MaxSize: 1 << 16, Help: "This send's vars, over the template's."},
		&core.SelectField{Id: "bmts_status", Name: "status", MaxSelect: 1,
			Values: []string{SendQueued, SendHeld, SendSent, SendSkipped, SendFailed, SendCanceled}},
		&core.TextField{Id: "bmts_reason", Name: "reason", Max: 2000, Help: "Why it was skipped or canceled."},
		&core.DateField{Id: "bmts_due", Name: "due", Help: "Not sent before this (its hold, or a retry's backoff)."},
		&core.NumberField{Id: "bmts_attempts", Name: "attempts", OnlyInt: true},
		&core.DateField{Id: "bmts_sent_at", Name: "sent_at"},
		&core.TextField{Id: "bmts_error", Name: "error", Max: 2000, Help: "The last error sending it."},
		&core.TextField{Id: "bmts_message_id", Name: "message_id", Max: 500},
	)
	c.Fields.Add(timestamps("bmts")...)
	// once per (template, key, address) when there's a key
	c.AddIndex("idx_bulkmail_template_sends_key", true, "template, key, email", "key != ''")
	c.AddIndex("idx_bulkmail_template_sends_status", false, "status, due", "")
	c.AddIndex("idx_bulkmail_template_sends_template", false, "template, created", "")
	c.AddIndex("idx_bulkmail_template_sends_sent_at", false, "sent_at", "")
	c.AddIndex("idx_bulkmail_template_sends_message_id", false, "message_id", "")
	return c
}

func createMailTemplates(tx core.App) error {
	for _, c := range []*core.Collection{templatesCollection(), templateSendsCollection()} {
		if _, err := tx.FindCollectionByNameOrId(c.Id); err == nil {
			continue
		}
		if err := tx.Save(c); err != nil {
			return fmt.Errorf("create %s: %w", c.Name, err)
		}
	}
	return convertTriggeredCampaigns(tx)
}

// convertTriggeredCampaigns turns each campaign with status template into a mail template (same id; its audience,
// schedule and rate are dropped), and removes the trigger fields from campaigns. The runs it fired stay as campaigns.
func convertTriggeredCampaigns(tx core.App) error {
	campaigns, err := tx.FindCollectionByNameOrId(CampaignsId)
	if err != nil {
		return nil // a fresh app: EnsureSchema creates campaigns without them
	}
	templates, err := tx.FindCollectionByNameOrId(TemplatesId)
	if err != nil {
		return err
	}
	var olds []*core.Record
	if err := tx.RecordQuery(campaigns).AndWhere(dbx.HashExp{"status": "template"}).All(&olds); err != nil {
		return err
	}
	for _, old := range olds {
		name := old.GetString("name")
		for n := 2; ; n++ {
			var dup int
			if err := tx.DB().Select("COUNT(*)").From(TemplatesCollection).Where(dbx.HashExp{"name": name}).Row(&dup); err != nil {
				return err
			}
			if dup == 0 {
				break
			}
			name = fmt.Sprintf("%s (%d)", old.GetString("name"), n)
		}
		t := core.NewRecord(templates)
		t.Id = old.Id // unsubscribe links already sent name it
		t.Set("name", name)
		for _, f := range []string{"subject", "html", "text", "vars", "transactional", "topic"} {
			t.Set(f, old.Get(f))
		}
		if err := tx.SaveNoValidate(t); err != nil {
			return fmt.Errorf("convert template %q: %w", old.GetString("name"), err)
		}
		if err := tx.Delete(old); err != nil {
			return err
		}
	}

	changed := false
	for _, name := range []string{"template_of", "trigger_key"} {
		if f := campaigns.Fields.GetByName(name); f != nil {
			campaigns.Fields.RemoveById(f.GetId())
			changed = true
		}
	}
	if campaigns.GetIndex("idx_bulkmail_campaigns_trigger") != "" {
		campaigns.RemoveIndex("idx_bulkmail_campaigns_trigger")
		changed = true
	}
	if st, ok := campaigns.Fields.GetByName("status").(*core.SelectField); ok {
		if i := slices.Index(st.Values, "template"); i >= 0 {
			st.Values = slices.Delete(st.Values, i, i+1)
			changed = true
		}
	}
	if !changed {
		return nil
	}
	return tx.Save(campaigns)
}

func dropMailTemplates(tx core.App) error {
	for _, id := range []string{TemplateSendsId, TemplatesId} {
		c, err := tx.FindCollectionByNameOrId(id)
		if err != nil {
			continue
		}
		c.System = false // a system collection can't be deleted
		if err := tx.SaveNoValidate(c); err != nil {
			return err
		}
		if err := tx.Delete(c); err != nil {
			return err
		}
	}
	return nil
}

// runFields are the fields a campaign record held for one send, which 0002_runs moves to its run.
var runFields = []string{"status", "status_reason", "scheduled_at", "started_at", "finished_at", "queued", "sent", "skipped", "failed"}

func migrateRuns(tx core.App) error {
	campaigns, err := tx.FindCollectionByNameOrId(CampaignsId)
	if err != nil {
		return err
	}
	runs, err := tx.FindCollectionByNameOrId(RunsId)
	if err != nil {
		return err
	}
	// the ledger is per run and address (a series' runs each mailed the same people), before rows move to their run
	sends, err := tx.FindCollectionByNameOrId(SendsId)
	if err != nil {
		return err
	}
	sends.RemoveIndex("idx_bulkmail_sends_campaign_email")
	sends.AddIndex("idx_bulkmail_sends_run_email", true, "run, email", "run != ''")
	if err := tx.Save(sends); err != nil {
		return err
	}
	var all []*core.Record
	if err := tx.RecordQuery(campaigns).OrderBy("created", "id").All(&all); err != nil {
		return err
	}
	byId := map[string]*core.Record{}
	isNext := map[string]bool{}
	for _, c := range all {
		byId[c.Id] = c
		if next := c.GetString("repeat_next"); next != "" {
			isNext[next] = true
		}
	}
	for _, head := range all {
		if isNext[head.Id] {
			continue // a later run of a series: handled with its first
		}
		chain := []*core.Record{head}
		for next := byId[head.GetString("repeat_next")]; next != nil && len(chain) <= len(all); next = byId[next.GetString("repeat_next")] {
			chain = append(chain, next)
		}
		for i, old := range chain {
			var sends int
			if err := tx.DB().Select("COUNT(*)").From(SendsCollection).Where(dbx.HashExp{"campaign": old.Id}).Row(&sends); err != nil {
				return err
			}
			if old.GetString("status") == StatusDraft || old.GetString("status") == "" {
				if sends == 0 {
					continue // never sent: no run
				}
				old.Set("status", StatusDone)
			}
			run := core.NewRecord(runs)
			run.Id = old.Id // unsubscribe links and feedback already out name it
			run.Set("campaign", head.Id)
			run.Set("n", i+1)
			for _, f := range runFields {
				run.Set(f, old.Get(f))
			}
			if err := tx.SaveNoValidate(run); err != nil {
				return fmt.Errorf("run of %q: %w", old.GetString("name"), err)
			}
			if _, err := tx.DB().Update(SendsCollection, dbx.Params{"run": run.Id, "campaign": head.Id},
				dbx.HashExp{"campaign": old.Id}).Execute(); err != nil {
				return err
			}
		}
		if len(chain) > 1 {
			last := chain[len(chain)-1] // editing a scheduled run changed it and every run after: the latest content
			for _, f := range repeatFields {
				head.Set(f, last.Get(f))
			}
			for _, old := range chain[1:] {
				if err := tx.Delete(old); err != nil {
					return err
				}
			}
		}
		head.Set("repeat_next", "")
		if err := syncCampaignRecord(tx, head); err != nil {
			return err
		}
		if err := tx.SaveNoValidate(head); err != nil {
			return err
		}
	}

	campaigns, err = tx.FindCollectionByNameOrId(CampaignsId)
	if err != nil {
		return err
	}
	if f := campaigns.Fields.GetByName("repeat_next"); f != nil {
		campaigns.Fields.RemoveById(f.GetId())
		return tx.Save(campaigns)
	}
	return nil
}

func indexSendsByEmail(tx core.App) error {
	for _, ix := range []struct{ id, name string }{
		{SendsId, "idx_bulkmail_sends_email"}, {TemplateSendsId, "idx_bulkmail_template_sends_email"},
	} {
		c, err := tx.FindCollectionByNameOrId(ix.id)
		if err != nil {
			return err
		}
		c.AddIndex(ix.name, false, "email, status", "")
		if err := tx.Save(c); err != nil {
			return err
		}
	}
	return nil
}
