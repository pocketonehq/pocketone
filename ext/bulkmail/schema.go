package bulkmail

import (
	"errors"
	"fmt"
	"slices"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/dbutils"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/types"
	"pocketone.dev/ext/extkit"
)

// The schema is a contract: these collection and field ids never change. The legacy PocketHost mothership creates
// the same collections from a JS migration (see [LegacyJSMigration]) before this extension ever runs there, and
// [EnsureSchema] accepts collections that already exist with these ids.
const (
	CampaignsCollection    = "_bulkmail_campaigns"
	RunsCollection         = "_bulkmail_runs"
	SendsCollection        = "_bulkmail_sends"
	SuppressionsCollection = "_bulkmail_suppressions"
	TopicsCollection       = "_bulkmail_topics"
	UnsubscribesCollection = "_bulkmail_unsubscribes"
	// mail templates and their sends: created by the extension's migrations ([Migrations]), not [EnsureSchema]
	TemplatesCollection     = "_bulkmail_templates"
	TemplateSendsCollection = "_bulkmail_template_sends"

	CampaignsId     = "pbc_bulkmail_campaigns"
	RunsId          = "pbc_bulkmail_runs"
	SendsId         = "pbc_bulkmail_sends"
	SuppressionsId  = "pbc_bulkmail_suppressions"
	TopicsId        = "pbc_bulkmail_topics"
	UnsubscribesId  = "pbc_bulkmail_unsubscribes"
	TemplatesId     = "pbc_bulkmail_templates"
	TemplateSendsId = "pbc_bulkmail_template_sends"
)

// Campaign and run statuses. A run is one send of a campaign; a campaign's status is its current run's (draft
// before its first).
const (
	StatusDraft     = "draft"
	StatusScheduled = "scheduled"
	StatusSending   = "sending"
	StatusPaused    = "paused"
	StatusDone      = "done"
	StatusCanceled  = "canceled"
)

// Send statuses.
const (
	SendQueued  = "queued"
	SendSent    = "sent"
	SendSkipped = "skipped"
	SendFailed  = "failed"
	// a mail template's send waiting out its hold, and one canceled before it went
	SendHeld     = "held"
	SendCanceled = "canceled"
)

// Suppression reasons.
const (
	ReasonUnsubscribed = "unsubscribed"
	ReasonBounced      = "bounced"
	ReasonComplained   = "complained"
	ReasonManual       = "manual"
)

// Collections returns the bulk mail collections as this version of the extension defines them.
func Collections() []*core.Collection {
	// topics first: campaigns and unsubscribes point at them; runs before the sends that point at them
	return []*core.Collection{topicsCollection(), campaignsCollection(), runsCollection(), sendsCollection(),
		suppressionsCollection(), unsubscribesCollection()}
}

func systemCollection(name, id string) *core.Collection {
	c := core.NewBaseCollection(name, id)
	c.System = true
	// nil rules: superusers only (also through the records API and realtime)
	c.ListRule, c.ViewRule, c.CreateRule, c.UpdateRule, c.DeleteRule = nil, nil, nil, nil, nil
	return c
}

func timestamps(prefix string) []core.Field {
	return []core.Field{
		&core.AutodateField{Id: prefix + "_created", Name: "created", OnCreate: true, System: true},
		&core.AutodateField{Id: prefix + "_updated", Name: "updated", OnCreate: true, OnUpdate: true, System: true},
	}
}

func campaignsCollection() *core.Collection {
	c := systemCollection(CampaignsCollection, CampaignsId)
	c.Fields.Add(
		&core.TextField{Id: "bmc_name", Name: "name", Required: true, Max: 200},
		&core.TextField{Id: "bmc_subject", Name: "subject", Max: 500},
		&core.EditorField{Id: "bmc_html", Name: "html", ConvertURLs: false},
		&core.TextField{Id: "bmc_text", Name: "text", Help: "Optional plain text body; generated from html when empty."},
		&core.TextField{Id: "bmc_from_name", Name: "from_name", Max: 200},
		&core.TextField{Id: "bmc_from_address", Name: "from_address", Max: 320},
		&core.JSONField{Id: "bmc_audience", Name: "audience", MaxSize: 1 << 16,
			Help: `{"collection":"users","filter":"verified = true","email_field":"email"} or {"sql":"SELECT email, id FROM users"}`},
		&core.JSONField{Id: "bmc_vars", Name: "vars", MaxSize: 1 << 16,
			Help: `{"name":"value"} or {"name":{"sql":"SELECT ... AS value"}}`},
		&core.SelectField{Id: "bmc_status", Name: "status", MaxSelect: 1,
			Values: []string{StatusDraft, StatusScheduled, StatusSending, StatusPaused, StatusDone, StatusCanceled},
			Help:   "Its current run's status (draft before the first run). Set by bulk mail."},
		&core.TextField{Id: "bmc_status_reason", Name: "status_reason", Max: 1000},
		&core.DateField{Id: "bmc_scheduled_at", Name: "scheduled_at",
			Help: "When the first run sends (empty: when started). While a run waits for its time, that time."},
		&core.NumberField{Id: "bmc_rate_per_sec", Name: "rate_per_sec", Min: types.Pointer(0.0)},
		// the totals of all its runs
		&core.NumberField{Id: "bmc_queued", Name: "queued", OnlyInt: true},
		&core.NumberField{Id: "bmc_sent", Name: "sent", OnlyInt: true},
		&core.NumberField{Id: "bmc_skipped", Name: "skipped", OnlyInt: true},
		&core.NumberField{Id: "bmc_failed", Name: "failed", OnlyInt: true},
		&core.TextField{Id: "bmc_test_to", Name: "test_to", Max: 1000},
		&core.DateField{Id: "bmc_started_at", Name: "started_at"},
		&core.DateField{Id: "bmc_finished_at", Name: "finished_at"},
		&core.NumberField{Id: "bmc_repeat_days", Name: "repeat_days", OnlyInt: true, Min: types.Pointer(0.0),
			Help: "Send again every this many days (0: once). The next run is scheduled when one starts."},
		&core.DateField{Id: "bmc_repeat_until", Name: "repeat_until", Help: "No run is scheduled after this time."},
		&core.BoolField{Id: "bmc_transactional", Name: "transactional",
			Help: "An account notice (a change to someone's account or subscription), not marketing: no unsubscribe footer or List-Unsubscribe headers, and unsubscribed addresses still get it. Bounced, complained and manually suppressed addresses are still skipped."},
		&core.RelationField{Id: "bmc_topic", Name: "topic", CollectionId: TopicsId, MaxSelect: 1,
			Help: "What the campaign is about. Its unsubscribe link removes the reader from this topic only. Empty on a transactional campaign."},
	)
	c.Fields.Add(timestamps("bmc")...)
	c.AddIndex("idx_bulkmail_campaigns_status", false, "status", "")
	return c
}

// runsCollection holds a campaign's runs: one per time it sends, each with its own ledger, status and counters.
func runsCollection() *core.Collection {
	c := systemCollection(RunsCollection, RunsId)
	c.Fields.Add(
		&core.RelationField{Id: "bmr_campaign", Name: "campaign", CollectionId: CampaignsId, MaxSelect: 1,
			Required: true, CascadeDelete: true},
		&core.NumberField{Id: "bmr_n", Name: "n", OnlyInt: true, Help: "The run's number in its campaign: 1, 2, ..."},
		&core.SelectField{Id: "bmr_status", Name: "status", MaxSelect: 1,
			Values: []string{StatusScheduled, StatusSending, StatusPaused, StatusDone, StatusCanceled}},
		&core.TextField{Id: "bmr_status_reason", Name: "status_reason", Max: 1000},
		&core.DateField{Id: "bmr_scheduled_at", Name: "scheduled_at"},
		&core.DateField{Id: "bmr_started_at", Name: "started_at"},
		&core.DateField{Id: "bmr_finished_at", Name: "finished_at"},
		&core.NumberField{Id: "bmr_queued", Name: "queued", OnlyInt: true},
		&core.NumberField{Id: "bmr_sent", Name: "sent", OnlyInt: true},
		&core.NumberField{Id: "bmr_skipped", Name: "skipped", OnlyInt: true},
		&core.NumberField{Id: "bmr_failed", Name: "failed", OnlyInt: true},
	)
	c.Fields.Add(timestamps("bmr")...)
	c.AddIndex("idx_bulkmail_runs_campaign_n", true, "campaign, n", "")
	c.AddIndex("idx_bulkmail_runs_status", false, "status, scheduled_at", "")
	return c
}

func sendsCollection() *core.Collection {
	c := systemCollection(SendsCollection, SendsId)
	c.Fields.Add(
		&core.RelationField{Id: "bms_campaign", Name: "campaign", CollectionId: CampaignsId, MaxSelect: 1,
			Required: true, CascadeDelete: true},
		&core.RelationField{Id: "bms_run", Name: "run", CollectionId: RunsId, MaxSelect: 1, CascadeDelete: true},
		&core.TextField{Id: "bms_email", Name: "email", Required: true, Max: 320},
		&core.TextField{Id: "bms_record_ref", Name: "record_ref", Max: 300},
		&core.JSONField{Id: "bms_data", Name: "data", MaxSize: 1 << 16,
			Help: "An SQL audience's row (without email), which {{record.*}} renders from at send time."},
		&core.SelectField{Id: "bms_status", Name: "status", MaxSelect: 1,
			Values: []string{SendQueued, SendSent, SendSkipped, SendFailed}},
		&core.TextField{Id: "bms_reason", Name: "reason", Max: 2000},
		&core.NumberField{Id: "bms_attempts", Name: "attempts", OnlyInt: true},
		&core.DateField{Id: "bms_retry_at", Name: "retry_at"},
		&core.DateField{Id: "bms_sent_at", Name: "sent_at"},
		&core.TextField{Id: "bms_message_id", Name: "message_id", Max: 500},
	)
	c.Fields.Add(timestamps("bms")...)
	// the ledger is one row per run and address (idx_bulkmail_sends_run_email, made by the 0002_runs migration once
	// every row has its run), so starting a run again never mails anyone twice
	c.AddIndex("idx_bulkmail_sends_status", false, "status, campaign", "")
	c.AddIndex("idx_bulkmail_sends_run", false, "run, status", "")
	c.AddIndex("idx_bulkmail_sends_sent_at", false, "sent_at", "")
	// feedback that names the original Message-ID finds its send
	c.AddIndex("idx_bulkmail_sends_message_id", false, "message_id", "")
	return c
}

func suppressionsCollection() *core.Collection {
	c := systemCollection(SuppressionsCollection, SuppressionsId)
	c.Fields.Add(
		&core.TextField{Id: "bmx_email", Name: "email", Required: true, Max: 320},
		&core.SelectField{Id: "bmx_reason", Name: "reason", MaxSelect: 1,
			Values: []string{ReasonUnsubscribed, ReasonBounced, ReasonComplained, ReasonManual}},
		&core.TextField{Id: "bmx_source", Name: "source", Max: 200},
		&core.TextField{Id: "bmx_campaign", Name: "campaign", Max: 100},
	)
	c.Fields.Add(timestamps("bmx")...)
	c.AddIndex("idx_bulkmail_suppressions_email", true, "email", "")
	return c
}

func topicsCollection() *core.Collection {
	c := systemCollection(TopicsCollection, TopicsId)
	c.Fields.Add(
		&core.TextField{Id: "bmt_name", Name: "name", Required: true, Max: 200},
		&core.TextField{Id: "bmt_description", Name: "description", Max: 1000},
		&core.NumberField{Id: "bmt_sort", Name: "sort", OnlyInt: true},
	)
	c.Fields.Add(timestamps("bmt")...)
	c.AddIndex("idx_bulkmail_topics_sort", false, "sort", "")
	return c
}

func unsubscribesCollection() *core.Collection {
	c := systemCollection(UnsubscribesCollection, UnsubscribesId)
	c.Fields.Add(
		&core.TextField{Id: "bmu_email", Name: "email", Required: true, Max: 320},
		&core.RelationField{Id: "bmu_topic", Name: "topic", CollectionId: TopicsId, MaxSelect: 1, Required: true,
			CascadeDelete: true},
		&core.TextField{Id: "bmu_source", Name: "source", Max: 200},
		&core.TextField{Id: "bmu_campaign", Name: "campaign", Max: 100},
	)
	c.Fields.Add(timestamps("bmu")...)
	c.AddIndex("idx_bulkmail_unsubscribes_email_topic", true, "email, topic", "")
	c.AddIndex("idx_bulkmail_unsubscribes_topic", false, "topic", "")
	return c
}

// EnsureSchema creates the bulk mail collections that don't exist yet, then applies the extension's [Migrations]. A collection that already exists (created by
// an earlier run, or by the legacy mothership's JS migration) must have the expected id, and each expected field it
// has must have the expected id, name and type; fields a newer version added are added to it, and fields the
// extension doesn't know are left alone. It's safe to call on every start.
func EnsureSchema(app core.App) error {
	for _, want := range Collections() {
		have, err := app.FindCollectionByNameOrId(want.Id)
		if err != nil {
			if byName, nameErr := app.FindCollectionByNameOrId(want.Name); nameErr == nil {
				return fmt.Errorf("bulkmail: collection %q exists with id %q, expected %q", want.Name, byName.Id, want.Id)
			}
			if err := app.Save(want); err != nil {
				return fmt.Errorf("bulkmail: create %s: %w", want.Name, err)
			}
			continue
		}
		added, err := checkCollection(have, want)
		if err != nil {
			return err
		}
		if added {
			if err := app.Save(have); err != nil {
				return fmt.Errorf("bulkmail: add fields to %s: %w", want.Name, err)
			}
		}
	}
	// then the extension's migrations (mail templates), which build on these collections
	if _, err := extkit.MigrateUp(app, Name, Migrations()); err != nil {
		return fmt.Errorf("bulkmail: migrations: %w", err)
	}
	return nil
}

// checkCollection checks have against want and adds to have the fields it lacks (reporting whether it added any).
func checkCollection(have, want *core.Collection) (bool, error) {
	if have.Name != want.Name {
		return false, fmt.Errorf("bulkmail: collection %q is named %q, expected %q", want.Id, have.Name, want.Name)
	}
	var errs []error
	added := false
	for _, wf := range want.Fields {
		hf := have.Fields.GetById(wf.GetId())
		if hf == nil {
			have.Fields.Add(wf) // a field a newer version added
			added = true
			continue
		}
		if hf.Type() != wf.Type() || hf.GetName() != wf.GetName() {
			errs = append(errs, fmt.Errorf("field %s is %s %q, expected %s %q",
				wf.GetId(), hf.Type(), hf.GetName(), wf.Type(), wf.GetName()))
		}
		// a select a newer version gave more values gets them
		if hs, ok := hf.(*core.SelectField); ok {
			if ws, ok := wf.(*core.SelectField); ok {
				for _, v := range ws.Values {
					if !slices.Contains(hs.Values, v) {
						hs.Values = append(hs.Values, v)
						added = true
					}
				}
			}
		}
	}
	if len(errs) > 0 {
		return false, fmt.Errorf("bulkmail: %s doesn't match the bulk mail schema: %w", want.Name, errors.Join(errs...))
	}
	for _, idx := range want.Indexes {
		name := dbutils.ParseIndex(idx).IndexName
		if have.GetIndex(name) == "" {
			have.Indexes = append(have.Indexes, idx) // an index a newer version added
			added = true
		}
	}
	return added, nil
}
