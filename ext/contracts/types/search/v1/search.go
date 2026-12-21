// Package searchtypesv1 holds the types every search shares, whatever does the searching: who a search is for, and
// what it found. It isn't a contract, and it assumes no storage model: a search over embedded documents, a full-text
// index of records and a site's page index all answer with the same Hit. llm.search/v1 answers with these, and
// llm.call/v1's Enrich adds hits to a prompt.
package searchtypesv1

// Viewer is who a search is for: a signed-in auth record (Collection and ID), or a guest (both empty). Matches from
// records they can't view (the collection's view rule, as PocketBase checks it) are left out.
type Viewer struct {
	Collection string `json:"collection,omitempty"`
	ID         string `json:"id,omitempty"`
}

// RecordRef names a PocketBase record.
type RecordRef struct {
	Collection string `json:"collection"`
	ID         string `json:"id"`
}

// Hit is one thing a search found: a piece of text, the item it's in, and where that item can be read. Index and ID
// identify the item in the provider's own terms; Title, Heading and URL are for people and prompts; Record is set when
// the item is a PocketBase record.
type Hit struct {
	// Index is what was searched, as the provider names it: a knowledge base, a collection, a site.
	Index string `json:"index"`
	// ID is the matched item within Index, stable across searches: a document path, a record id, a page path.
	ID string `json:"id"`
	// Title is the item's name as a person reads it ("Install guide", "docs › install.md"). Empty: use ID.
	Title string `json:"title,omitempty"`
	// Heading is the section of the item the text is in ("Install › macOS"), when the item has sections.
	Heading string `json:"heading,omitempty"`
	// Text is the matched text: a passage, a chunk or a snippet.
	Text string `json:"text"`
	// URL links to where the item is published, when the provider knows.
	URL string `json:"url,omitempty"`
	// Record is the record the item is, or was made from.
	Record *RecordRef `json:"record,omitempty"`
	// Score orders the hits of one search, higher first. Scores from different searches or providers don't compare.
	Score float64 `json:"score"`
}

// Label is how a hit is named to a person or a model: its title (or ID) and heading, "docs › install.md › macOS".
func (h Hit) Label() string {
	l := h.Title
	if l == "" {
		l = h.ID
	}
	if h.Heading != "" {
		l += " › " + h.Heading
	}
	return l
}
