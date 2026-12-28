package sessions

import (
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"pocketone.dev/ext/extkit"
)

const records = "_sessions_records"

// Migrations implements extkit.Migrator.
func (*Extension) Migrations() []extkit.Migration {
	return []extkit.Migration{{Name: "0001_records", Up: createRecords, Down: dropRecords}}
}

func createRecords(tx core.App) error {
	c := core.NewBaseCollection(records, "p1_sessions_rec")
	c.System = true
	id := c.Fields.GetByName("id").(*core.TextField)
	id.Min, id.Max = 32, 32
	id.Pattern = "^[a-z0-9]{32}$"
	id.AutogeneratePattern = "[a-z0-9]{32}"
	one := 1.0
	c.Fields.Add(
		&core.TextField{Id: "sr_collection", Name: "collection_id", System: true, Required: true},
		&core.TextField{Id: "sr_record", Name: "record_id", System: true, Required: true},
		&core.SelectField{Id: "sr_platform", Name: "platform", Values: []string{"web", "desktop", "mobile"}, MaxSelect: 1, System: true, Required: true},
		&core.NumberField{Id: "sr_seq", Name: "seq", System: true, Required: true, OnlyInt: true, Min: &one},
		&core.NumberField{Id: "sr_expires", Name: "expires_at", System: true, Required: true, OnlyInt: true, Min: &one},
		&core.AutodateField{Id: "sr_created", Name: "created", OnCreate: true, System: true},
		&core.AutodateField{Id: "sr_updated", Name: "updated", OnCreate: true, OnUpdate: true, System: true},
	)
	c.AddIndex("idx_sessions_group", true, "collection_id, record_id, platform, seq", "")
	c.AddIndex("idx_sessions_expiry", false, "expires_at", "")
	return tx.Save(c)
}

func dropRecords(tx core.App) error {
	c, err := tx.FindCollectionByNameOrId(records)
	if err != nil {
		return err
	}
	c.System = false
	if err := tx.SaveNoValidate(c); err != nil {
		return err
	}
	return tx.Delete(c)
}
