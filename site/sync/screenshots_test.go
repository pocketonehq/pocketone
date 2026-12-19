package main

import (
	"image"
	"image/color"
	pngenc "image/png"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestWebpLossless(t *testing.T) {
	if _, err := exec.LookPath("cwebp"); err != nil {
		t.Skip("cwebp not installed")
	}
	dir := t.TempDir()
	png := filepath.Join(dir, "in.png")
	// A small PNG with some detail, so the lossy encoder has something to drop.
	img := image.NewRGBA(image.Rect(0, 0, 16, 16))
	for x := 0; x < 16; x++ {
		for y := 0; y < 16; y++ {
			img.Set(x, y, color.RGBA{uint8(x * 16), uint8(y * 16), uint8(x * y), 255})
		}
	}
	f, err := os.Create(png)
	if err != nil {
		t.Fatal(err)
	}
	if err := pngenc.Encode(f, img); err != nil {
		t.Fatal(err)
	}
	f.Close()
	for _, c := range []struct {
		args []string
		want bool
	}{{[]string{"-lossless"}, true}, {[]string{"-q", "80"}, false}} {
		out := filepath.Join(dir, "out.webp")
		args := append(append([]string{"-quiet"}, c.args...), png, "-o", out)
		if b, err := exec.Command("cwebp", args...).CombinedOutput(); err != nil {
			t.Fatalf("cwebp %v: %v\n%s", c.args, err, b)
		}
		webp, _ := os.ReadFile(out)
		if got := webpLossless(webp); got != c.want {
			t.Errorf("cwebp %v: webpLossless = %v, want %v", c.args, got, c.want)
		}
	}
	if webpLossless([]byte("not a webp")) {
		t.Error("webpLossless accepted a non-WebP file")
	}
}
