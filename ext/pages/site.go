package pages

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"regexp"
	"strings"

	"ganigeorgiev.com/pocketbase/pocketbase/core"

	pagesv1 "pocketone.dev/ext/contracts/pages/v1"
)

var siteName = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// Site implements [pagesv1.Pages]: another site, with a route table and a module cache of its own.
func (p *Pages) Site(o pagesv1.Options) (pagesv1.Site, error) {
	switch {
	case !siteName.MatchString(o.Name):
		return nil, fmt.Errorf("pages: site name %q: use lowercase letters, digits and dashes", o.Name)
	case !strings.HasPrefix(o.Base, "/") || strings.HasSuffix(o.Base, "/"):
		return nil, fmt.Errorf("pages: site %s: base %q must start with / and not end with one", o.Name, o.Base)
	case o.Folder != "" && (!strings.HasPrefix(o.Folder, "_") || strings.Contains(o.Folder, "/")):
		return nil, fmt.Errorf("pages: site %s: folder %q must be a folder of pb_pages that starts with _", o.Name, o.Folder)
	}
	files := joined{own: o.Own}
	for _, s := range o.Sources {
		if s.At != "" && !fs.ValidPath(s.At) || s.At == "." {
			return nil, fmt.Errorf("pages: site %s: %q isn't a folder", o.Name, s.At)
		}
		files.layers = append(files.layers, layer{s.At, s.Files})
	}
	folder := o.Folder
	if folder == "" {
		folder = "_" + o.Name // only for the paths in error messages and __filename
	}
	s := &Pages{app: p.app, cfg: p.cfg, dir: filepath.Join(p.dir, folder), name: o.Name, base: o.Base, extra: o.Extra, parent: p}
	s.open = func() (*tree, error) {
		all := joined{layers: files.layers, own: files.own}
		var t tree
		if o.Folder != "" {
			disk, err := openDir(s.dir)
			if err != nil && !errors.Is(err, fs.ErrNotExist) {
				return nil, err
			}
			if err == nil {
				all.layers = append(all.layers[:len(all.layers):len(all.layers)], layer{"", disk.FS})
				t.closers = disk.closers
			}
		}
		t.FS = &all
		return &t, nil
	}
	s.refresh(true)
	return site{s}, nil
}

// site is a [Pages] made by [Pages.Site].
type site struct{ p *Pages }

// Serve implements [pagesv1.Site].
func (s site) Serve(e *core.RequestEvent) error {
	t := s.p.Table()
	if t == nil {
		return e.NotFoundError("", nil)
	}
	root, err := s.p.open()
	if err != nil {
		return err
	}
	defer root.Close()
	route, params, fingerprinted := t.Match(s.p.under(e.Request.URL.Path), func(r *Route) string { return s.p.hashes.get(root, r.File) })
	if route != nil {
		return s.p.answer(e, root, route, params, fingerprinted)
	}
	if t.NotFoundRoute == nil {
		return e.NotFoundError("", nil)
	}
	return s.p.renderStatus(e, root, t.NotFoundRoute, map[string]string{}, 404)
}

// Static implements [pagesv1.Site].
func (s site) Static(urlPath string) bool {
	t := s.p.Table()
	if t == nil {
		return false
	}
	root, err := s.p.open()
	if err != nil {
		return false
	}
	defer root.Close()
	route, _, _ := t.Match(s.p.under(urlPath), func(r *Route) string { return s.p.hashes.get(root, r.File) })
	return route != nil && route.Kind == KindStatic
}

// Find implements [pagesv1.Site].
func (s site) Find(kind string) []string {
	if t := s.p.Table(); t != nil {
		return t.extra[kind]
	}
	return nil
}

// under is urlPath from the top of the site.
func (p *Pages) under(urlPath string) string { return strings.TrimPrefix(urlPath, p.base) }
