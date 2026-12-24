package main

// The screenshot catalog (site/screenshots.json): every product screenshot in the docs, with what it shows, the pages
// that use it, the feature it depends on and how to take it again, so a change to a feature finds its screenshots.
// site/sync checks it on every run: each file exists and is a lossless WebP, each listed page shows it, and every
// image under docs/screenshots is listed. Starter kit pages get their screenshots from it. It also refuses a JPEG or a
// lossy WebP anywhere in the docs and blog (checkLossless): take screenshots with site/screenshot.mjs.

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

const (
	screenshotsFile = "site/screenshots.json"
	screenshotsDir  = "site/pb_pages/(main)/docs/screenshots"
	homePage        = "site/pb_pages/(splash)/index.ejs"
)

type screenshot struct {
	File    string   `json:"file"`
	Shows   string   `json:"shows"`
	Pages   []string `json:"pages"`
	Feature string   `json:"feature"`
	Retake  string   `json:"retake"`
}

func loadScreenshots(root string) ([]screenshot, error) {
	raw, err := os.ReadFile(filepath.Join(root, screenshotsFile))
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var doc struct {
		Screenshots []screenshot `json:"screenshots"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("%s: %w", screenshotsFile, err)
	}
	return doc.Screenshots, nil
}

// screenshotURL is where the site serves a screenshot file.
func screenshotURL(file string) string {
	if rest, ok := strings.CutPrefix(file, "site/pb_pages/(main)"); ok {
		return rest
	}
	return "/" + file
}

// checkScreenshots fails when the catalog and the docs disagree: a missing file, a listed page that doesn't show it,
// or an image under docs/screenshots the catalog doesn't list. pageText is a page's text by URL (generated pages from
// out, the rest from disk).
func checkScreenshots(root string, out map[string]string) error {
	shots, err := loadScreenshots(root)
	if err != nil {
		return err
	}
	listed := map[string]bool{}
	var problems []string
	for _, s := range shots {
		listed[s.File] = true
		if _, err := os.Stat(filepath.Join(root, s.File)); err != nil {
			problems = append(problems, s.File+": no such file")
		} else if !strings.HasSuffix(s.File, ".webp") {
			problems = append(problems, s.File+": a screenshot is a lossless .webp (node site/screenshot.mjs)")
		}
		if s.Shows == "" || s.Feature == "" || s.Retake == "" || len(s.Pages) == 0 {
			problems = append(problems, s.File+": needs shows, feature, retake and pages")
		}
		for _, p := range s.Pages {
			text, ok := pageText(root, out, p)
			if !ok {
				problems = append(problems, fmt.Sprintf("%s: page %s doesn't exist", s.File, p))
			} else if !strings.Contains(text, path.Base(s.File)) {
				problems = append(problems, fmt.Sprintf("%s: page %s doesn't show it", s.File, p))
			}
		}
	}
	entries, err := os.ReadDir(filepath.Join(root, screenshotsDir))
	if err != nil {
		problems = append(problems, err.Error())
	}
	for _, e := range entries {
		if f := screenshotsDir + "/" + e.Name(); !e.IsDir() && !listed[f] {
			problems = append(problems, f+": not in "+screenshotsFile+" (say what it shows, where, the feature and how to retake it)")
		}
	}
	problems = append(problems, checkLossless(root)...)
	if len(problems) > 0 {
		sort.Strings(problems)
		return fmt.Errorf("screenshots:\n  %s", strings.Join(problems, "\n  "))
	}
	return nil
}

// losslessRoots are the folders whose images pocketone.dev serves in the docs and blog: the site's pages and every
// extension's docs folder (ext/*/docs, matched in checkLossless).
var losslessRoots = []string{"site/pb_pages/(main)", "ext"}

// checkLossless refuses a JPEG, or a WebP that isn't lossless, in the docs and blog: screenshots there must stay sharp.
// PNG is lossless and allowed (logos, icons); new screenshots are lossless WebP from site/screenshot.mjs.
func checkLossless(root string) []string {
	var problems []string
	for _, top := range losslessRoots {
		filepath.WalkDir(filepath.Join(root, top), func(p string, d os.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			rel, _ := filepath.Rel(root, p)
			rel = filepath.ToSlash(rel)
			if d.IsDir() {
				if d.Name() == "node_modules" || d.Name() == "pb_data" {
					return filepath.SkipDir
				}
				return nil
			}
			if top == "ext" && !strings.Contains(rel, "/docs/") {
				return nil
			}
			switch strings.ToLower(path.Ext(rel)) {
			case ".jpg", ".jpeg":
				problems = append(problems, rel+": JPEG is lossy; use a lossless WebP (node site/screenshot.mjs, or cwebp -lossless from a PNG)")
			case ".webp":
				raw, err := os.ReadFile(p)
				if err != nil {
					problems = append(problems, rel+": "+err.Error())
				} else if !webpLossless(raw) {
					problems = append(problems, rel+": lossy WebP; encode it lossless (cwebp -lossless from a PNG)")
				}
			}
			return nil
		})
	}
	return problems
}

// webpLossless reports whether a WebP file holds only lossless image data: a VP8L chunk and no lossy VP8 chunk (an
// animated or alpha WebP can carry either inside its frames, so every chunk is checked).
func webpLossless(raw []byte) bool {
	if len(raw) < 12 || !bytes.Equal(raw[0:4], []byte("RIFF")) || !bytes.Equal(raw[8:12], []byte("WEBP")) {
		return false
	}
	return chunksLossless(raw[12:])
}

func chunksLossless(b []byte) bool {
	sawImage := false
	for len(b) >= 8 {
		id := string(b[0:4])
		n := int(binary.LittleEndian.Uint32(b[4:8]))
		if n < 0 || 8+n > len(b) {
			return false
		}
		body := b[8 : 8+n]
		switch id {
		case "VP8 ":
			return false
		case "VP8L":
			sawImage = true
		case "ANMF": // an animation frame: 16 bytes of header, then its own chunks
			if len(body) < 16 || !chunksLossless(body[16:]) {
				return false
			}
			sawImage = true
		}
		b = b[8+n+n%2:]
	}
	return sawImage
}

// pageText is the source of the page at a site URL: a generated page from out (an extension's docs included), else
// the file on disk (a page's .md, or its folder's index.md, under (main)/docs). "/" is the home page.
func pageText(root string, out map[string]string, url string) (string, bool) {
	if url == "/" {
		raw, err := os.ReadFile(filepath.Join(root, homePage))
		return string(raw), err == nil
	}
	rel := strings.TrimPrefix(url, "/")
	for _, c := range []string{mainDir + "/" + rel + ".md", mainDir + "/" + rel + "/index.md"} {
		if t, ok := out[c]; ok {
			return t, true
		}
		if raw, err := os.ReadFile(filepath.Join(root, c)); err == nil {
			return string(raw), true
		}
	}
	return "", false
}
