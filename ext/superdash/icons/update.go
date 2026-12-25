//go:build ignore

// Command update vendors one release of Lucide (https://lucide.dev, ISC) as lucide.txt, the icons Superdash draws:
//
//	cd ext/superdash/icons && go run update.go 1.96.0
//
// It downloads the lucide-static package of that version from npm, and writes lucide.txt (one icon a line: its name, a
// tab, and what's inside its <svg>), LICENSE and VERSION. An icon that isn't plain shapes stops it, so nothing that can
// run or load anything gets in.
package main

import (
	"archive/tar"
	"compress/gzip"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path"
	"regexp"
	"sort"
	"strings"
	"time"
)

var (
	outer = regexp.MustCompile(`(?s)^\s*(?:<!--.*?-->\s*)?<svg\s[^>]*viewBox="0 0 24 24"[^>]*>(.*)</svg>\s*$`)
	// a shape with plain attributes, and nothing else
	shape = regexp.MustCompile(`^<(path|circle|ellipse|line|polyline|polygon|rect)((?: [a-z][a-z0-9-]*="[A-Za-z0-9 .,-]*")*) ?/>$`)
	space = regexp.MustCompile(`>\s+<`)
	name  = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
)

func main() {
	if len(os.Args) != 2 {
		log.Fatal("usage: go run update.go <version>, such as 1.96.0")
	}
	version := os.Args[1]
	url := "https://registry.npmjs.org/lucide-static/-/lucide-static-" + version + ".tgz"
	log.Println("downloading", url)
	client := &http.Client{Timeout: 2 * time.Minute}
	res, err := client.Get(url)
	if err != nil {
		log.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		log.Fatalf("%s: %s", url, res.Status)
	}
	zip, err := gzip.NewReader(res.Body)
	if err != nil {
		log.Fatal(err)
	}
	icons := map[string]string{}
	license := ""
	for files := tar.NewReader(zip); ; {
		h, err := files.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			log.Fatal(err)
		}
		isIcon := path.Dir(h.Name) == "package/icons" && path.Ext(h.Name) == ".svg"
		if !isIcon && h.Name != "package/LICENSE" {
			continue
		}
		b, err := io.ReadAll(io.LimitReader(files, 1<<20))
		if err != nil {
			log.Fatal(err)
		}
		if !isIcon {
			license = string(b)
			continue
		}
		n := strings.TrimSuffix(path.Base(h.Name), ".svg")
		inner, err := inside(string(b))
		if err != nil || !name.MatchString(n) {
			log.Fatalf("%s: %v", h.Name, err)
		}
		icons[n] = inner
	}
	if len(icons) < 1000 || license == "" {
		log.Fatalf("found %d icons and a license of %d bytes: is this a lucide-static package?", len(icons), len(license))
	}
	names := make([]string, 0, len(icons))
	for n := range icons {
		names = append(names, n)
	}
	sort.Strings(names)
	var out strings.Builder
	for _, n := range names {
		fmt.Fprintf(&out, "%s\t%s\n", n, icons[n])
	}
	write("lucide.txt", out.String())
	write("LICENSE", license)
	write("VERSION", version+"\n")
	log.Printf("wrote %d icons of Lucide %s", len(names), version)
}

// inside is what's in an icon's <svg>, on one line.
func inside(svg string) (string, error) {
	m := outer.FindStringSubmatch(svg)
	if m == nil {
		return "", fmt.Errorf("not an <svg> with viewBox 0 0 24 24")
	}
	inner := space.ReplaceAllString(strings.TrimSpace(m[1]), "><")
	for _, s := range strings.SplitAfter(inner, "/>") {
		if s != "" && !shape.MatchString(s) {
			return "", fmt.Errorf("not a plain shape: %s", s)
		}
	}
	if inner == "" {
		return "", fmt.Errorf("empty")
	}
	return strings.ReplaceAll(inner, " />", "/>"), nil
}

func write(file, text string) {
	if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
		log.Fatal(err)
	}
}
