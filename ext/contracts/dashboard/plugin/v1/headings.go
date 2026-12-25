package pluginv1

// The sidebar's usual items. Plugins that use the same one share it, each with its own tabs. A plugin with none of these in mind names its
// own, which comes after them.
const (
	HeadingCollections = "Collections" // the app's records
	HeadingDatabase    = "Database"    // how collections are made up, and moving them between apps
	HeadingMail        = "Mail"        // what the app sends, and through whom
	HeadingBilling     = "Billing"     // what the app sells, and who takes the money
	HeadingAI          = "AI"          // language models, and search built on them
	HeadingSite        = "Site"        // the app's name and address, and what crawlers read
	HeadingAccess      = "Access"      // who may do what
	HeadingSystem      = "System"      // keeping the app running
)

// Headings are the usual headings in the order the sidebar shows them.
var Headings = []string{HeadingCollections, HeadingDatabase, HeadingMail, HeadingBilling, HeadingAI, HeadingSite,
	HeadingAccess, HeadingSystem}
