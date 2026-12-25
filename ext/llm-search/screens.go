package llmsearch

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/url"
	"strconv"
	"strings"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"

	searchv1 "pocketone.dev/ext/contracts/llm/search/v1"
	"pocketone.dev/ext/extkit"
)

// Search's unpublished API, at /api/_ext/llm-search/: for its own dashboard pages (superdash/), and nothing else. It
// changes with them, with no promise to anyone else; what others call is llm.search/v1.

const (
	documentsPerPage = 100
	// shownText is how much of a document its page shows; the rest is in the stored file.
	shownText = 200_000
)

// documentPage is one page of a bucket's documents.
type documentPage struct {
	Documents []searchv1.Document `json:"documents"`
	Total     int64               `json:"total"`
	Page      int                 `json:"page"`
	Last      int                 `json:"last"`
}

// documentText is a document with its text. File is where PocketBase keeps the whole of it.
type documentText struct {
	Document searchv1.Document `json:"document"`
	Text     string            `json:"text"`
	Whole    bool              `json:"whole"`
	File     string            `json:"file"`
	Problem  string            `json:"problem,omitempty"` // why there's no text
}

func (s *service) bindScreens(se *core.ServeEvent) {
	g := extkit.ExtRoutes(se, Name)
	g.GET("/documents", extkit.ExtJSON(func(e *core.RequestEvent) (any, error) {
		q := e.Request.URL.Query()
		page, _ := strconv.Atoi(q.Get("page"))
		return s.documentPage(q.Get("bucket"), q.Get("source"), page)
	}))
	g.GET("/document", extkit.ExtJSON(func(e *core.RequestEvent) (any, error) {
		q := e.Request.URL.Query()
		return s.documentText(q.Get("bucket"), q.Get("source"), q.Get("name"))
	}))
	// a file or zip as a form's file: page code can't hold a zip's bytes, so it can't call the contract's upload
	g.POST("/upload", extkit.ExtJSON(s.uploadForm)).Bind(apis.BodyLimit(MaxZipBytes + 1<<20))
}

// documentPage lists a bucket's documents, or one source's, by name.
func (s *service) documentPage(bucket, source string, page int) (documentPage, error) {
	b, err := s.findBucket(bucket)
	if err != nil {
		return documentPage{}, err
	}
	where := dbx.HashExp{"bucket": b.Id}
	if source != "" {
		src, err := s.findSource(b.Id, source)
		if err != nil {
			return documentPage{}, err
		}
		where["src"] = src.Id
	}
	out := documentPage{Documents: []searchv1.Document{}}
	if out.Total, err = s.app.CountRecords(DocumentsCollection, where); err != nil {
		return documentPage{}, err
	}
	out.Last = max(1, int((out.Total+documentsPerPage-1)/documentsPerPage))
	out.Page = min(max(page, 1), out.Last)
	var recs []*core.Record
	if err := s.app.RecordQuery(DocumentsCollection).AndWhere(where).OrderBy("name", "id").
		Limit(documentsPerPage).Offset(int64((out.Page - 1) * documentsPerPage)).All(&recs); err != nil {
		return documentPage{}, err
	}
	names, err := s.sourceNames(b.Id)
	if err != nil {
		return documentPage{}, err
	}
	embedded, err := s.embeddedIn(recs)
	if err != nil {
		return documentPage{}, err
	}
	for _, r := range recs {
		d := documentOf(bucket, names[r.GetString("src")], r)
		d.Embedded = embedded[r.Id]
		out.Documents = append(out.Documents, d)
	}
	return out, nil
}

func (s *service) sourceNames(bucketID string) (map[string]string, error) {
	var rows []struct {
		ID   string `db:"id"`
		Name string `db:"name"`
	}
	if err := s.app.DB().Select("id", "name").From(SourcesCollection).Where(dbx.HashExp{"bucket": bucketID}).All(&rows); err != nil {
		return nil, err
	}
	out := map[string]string{}
	for _, r := range rows {
		out[r.ID] = r.Name
	}
	return out, nil
}

// embeddedIn counts the chunks of each document that have the app's model's vectors. A ready one has them all.
func (s *service) embeddedIn(docs []*core.Record) (map[string]int, error) {
	out := map[string]int{}
	var unfinished []any
	for _, d := range docs {
		if d.GetString("status") == StatusReady {
			out[d.Id] = d.GetInt("chunks")
		} else {
			unfinished = append(unfinished, d.Id)
		}
	}
	model, err := s.knownModel()
	if err != nil || model == "" || len(unfinished) == 0 {
		return out, err
	}
	var rows []struct {
		Document string `db:"document"`
		N        int    `db:"n"`
	}
	err = s.app.DB().Select("document", "count(*) AS n").From(ChunksCollection).
		Where(dbx.And(dbx.In("document", unfinished...), dbx.HashExp{"model": model}, dbx.NewExp("vector != ''"))).
		GroupBy("document").All(&rows)
	for _, r := range rows {
		out[r.Document] = r.N
	}
	return out, err
}

func (s *service) documentText(bucket, source, name string) (documentText, error) {
	b, err := s.findBucket(bucket)
	if err != nil {
		return documentText{}, err
	}
	src, err := s.findSource(b.Id, source)
	if err != nil {
		return documentText{}, err
	}
	d, err := s.findDocument(src.Id, name)
	if err != nil {
		return documentText{}, &extkit.Error{Code: "not_found", Status: 404, Message: err.Error()}
	}
	embedded, err := s.embeddedIn([]*core.Record{d})
	if err != nil {
		return documentText{}, err
	}
	out := documentText{Document: documentOf(bucket, source, d), Whole: true,
		File: "/api/files/" + d.BaseFilesPath() + "/" + url.PathEscape(d.GetString("text"))}
	out.Document.Embedded = embedded[d.Id]
	fsys, err := s.app.NewFilesystem()
	if err != nil {
		return documentText{}, err
	}
	defer fsys.Close()
	if out.Text, err = readText(fsys, d); err != nil {
		out.Problem = err.Error()
	}
	if len(out.Text) > shownText {
		out.Text, out.Whole = strings.ToValidUTF8(out.Text[:shownText], ""), false
	}
	return out, nil
}

// uploadForm adds the form's file to a bucket through the contract's Upload. Content that's already in the bucket under
// another name is refused with the code "duplicate", unless sure is set.
func (s *service) uploadForm(e *core.RequestEvent) (any, error) {
	var in struct {
		Bucket  string `json:"bucket"`
		Replace string `json:"replace"`
		Sure    bool   `json:"sure"`
	}
	files, err := e.FindUploadedFiles("file")
	if err != nil {
		return nil, badRequest("choose a file")
	}
	if err := e.BindBody(&in); err != nil {
		return nil, badRequest(err.Error())
	}
	f := files[0]
	if !in.Sure && in.Replace == "" {
		r, err := f.Reader.Open()
		if err != nil {
			return nil, err
		}
		h := sha256.New()
		_, err = io.Copy(h, r)
		if err = errors.Join(err, r.Close()); err != nil {
			return nil, err
		}
		if err := s.duplicate(in.Bucket, f.OriginalName, hex.EncodeToString(h.Sum(nil))); err != nil {
			return nil, err
		}
	}
	r, err := f.Reader.Open()
	if err != nil {
		return nil, err
	}
	defer r.Close()
	q := url.Values{"bucket": {in.Bucket}, "name": {f.OriginalName}, "replace": {in.Replace}}
	return searchv1.Contract.Must(s.app).Upload(e.Request.Context(), extkit.Internal, extkit.RawIn{Query: q, Body: r})
}

// duplicate is an error when the bucket has a source with this content under another name.
func (s *service) duplicate(bucket, name, hash string) error {
	b, err := s.findBucket(bucket)
	if err != nil {
		return err
	}
	same, err := s.app.FindAllRecords(SourcesCollection, dbx.HashExp{"bucket": b.Id, "hash": hash})
	if err != nil {
		return err
	}
	for _, src := range same {
		if src.GetString("name") == name {
			return nil // the same file again: nothing changes
		}
	}
	if len(same) == 0 {
		return nil
	}
	return &extkit.Error{Code: "duplicate", Status: 409,
		Message: fmt.Sprintf("%s is the same as %s, already in this bucket.", name, same[0].GetString("name"))}
}
