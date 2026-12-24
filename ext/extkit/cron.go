package extkit

import "ganigeorgiev.com/pocketbase/pocketbase/core"

// CronPrefix starts the name of every cron job PocketOne's extensions add, as __pb starts PocketBase's own.
const CronPrefix = "__p1_ext_"

// CronName is the name of an extension's cron job, as Settings → Crons lists it: CronName("llm-search", "refresh") is
// __p1_ext_llm-search_refresh__. ext is the extension's Name() as it is, hyphens included, so what comes between the
// prefix and the next underscore is always the extension. job is lowercase words joined by underscores.
func CronName(ext, job string) string { return CronPrefix + ext + "_" + job + "__" }

// Cron adds an extension's cron job, named by [CronName]. schedule is a cron expression; a bad one panics, as it's
// written in the extension's code. PocketBase keeps one job per name: adding the same one again replaces the first.
func Cron(app core.App, ext, job, schedule string, run func()) {
	app.Cron().MustAdd(CronName(ext, job), schedule, run)
}
