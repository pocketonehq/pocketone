package pluginv1

// The sidebar's usual items. Plugins that use the same one share it, each with its own tabs. A plugin with none of these in mind names its
// own, which goes last in the Features group.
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

// Group is a part of the sidebar: a label that isn't a link, and the usual items under it.
type Group struct {
	Label    string
	Headings []string
}

// GroupFeatures is the label of the group that also gets the items plugins name themselves.
const GroupFeatures = "Features"

// Groups are the sidebar's groups and the usual items in each, in the order they're shown.
var Groups = []Group{
	{"Data", []string{HeadingCollections, HeadingDatabase}},
	{GroupFeatures, []string{HeadingMail, HeadingAI}},
	{"Settings", []string{HeadingSite, HeadingBilling, HeadingAccess, HeadingSystem}},
}
