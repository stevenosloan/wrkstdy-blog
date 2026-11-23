package site

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestMosaics(t *testing.T) {
	b := &builder{md: newMarkdown()}
	tests := []struct{ name, src, want string }{
		{"images one per line, captioned", "![A](/a.jpg)\n![B](/b.jpg)\nBoth *days*.",
			"<figure class=\"mosaic\">\n<div class=\"mosaic-grid\">" +
				"\n<a class=\"mosaic-item\" href=\"/a.jpg\" style=\"--ratio: 1.0000\"><img src=\"/a.jpg\" alt=\"A\"></a>" +
				"\n<a class=\"mosaic-item\" href=\"/b.jpg\" style=\"--ratio: 1.0000\"><img src=\"/b.jpg\" alt=\"B\"></a></div>" +
				"\n<figcaption>Both <em>days</em>.</figcaption>\n</figure>\n"},
		{"no caption", "![A](/a.jpg)\n![B](/b.jpg)",
			"<figure class=\"mosaic\">\n<div class=\"mosaic-grid\">" +
				"\n<a class=\"mosaic-item\" href=\"/a.jpg\" style=\"--ratio: 1.0000\"><img src=\"/a.jpg\" alt=\"A\"></a>" +
				"\n<a class=\"mosaic-item\" href=\"/b.jpg\" style=\"--ratio: 1.0000\"><img src=\"/b.jpg\" alt=\"B\"></a></div>\n</figure>\n"},
		{"attribute blocks still apply", "![A](/a.jpg){loading=eager}\n![B](/b.jpg)",
			"<figure class=\"mosaic\">\n<div class=\"mosaic-grid\">" +
				"\n<a class=\"mosaic-item\" href=\"/a.jpg\" style=\"--ratio: 1.0000\"><img src=\"/a.jpg\" alt=\"A\" loading=\"eager\"></a>" +
				"\n<a class=\"mosaic-item\" href=\"/b.jpg\" style=\"--ratio: 1.0000\"><img src=\"/b.jpg\" alt=\"B\"></a></div>\n</figure>\n"},
		{"a blank line makes two figures", "![A](/a.jpg)\n\n![B](/b.jpg)",
			"<figure>\n<img src=\"/a.jpg\" alt=\"A\">\n</figure>\n<figure>\n<img src=\"/b.jpg\" alt=\"B\">\n</figure>\n"},
		{"text beside an image is a figure, not a mosaic", "![A](/a.jpg) and\n![B](/b.jpg)",
			"<p><img src=\"/a.jpg\" alt=\"A\"> and\n<img src=\"/b.jpg\" alt=\"B\"></p>\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := b.renderMarkdown([]byte(tt.src), nil)
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Errorf("got  %q\nwant %q", got, tt.want)
			}
		})
	}
}

func TestBundleMosaic(t *testing.T) {
	dir := t.TempDir()
	writeJPEG(t, filepath.Join(dir, "wide.jpg"), 1000, 500)
	writeJPEG(t, filepath.Join(dir, "tall.jpg"), 500, 1000)
	b := &builder{md: newMarkdown(), photos: newPhotos(t.TempDir())}
	page := &pageInfo{URL: "/journal/lake-day/", Bundle: dir, photos: b.photos}
	got, err := b.renderMarkdown([]byte("![Wide](wide.jpg)\n![Tall](tall.jpg)"), page)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`style="--ratio: 2.0000"><picture>`,
		`style="--ratio: 0.5000"><picture>`,
		`href="/assets/photos/journal/lake-day/wide.960w.`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in\n%s", want, got)
		}
	}
}

func TestWideFigures(t *testing.T) {
	dir := t.TempDir()
	writeJPEG(t, filepath.Join(dir, "wide.jpg"), 1000, 500)
	writeJPEG(t, filepath.Join(dir, "square.jpg"), 500, 500)
	b := &builder{md: newMarkdown(), photos: newPhotos(t.TempDir())}
	page := &pageInfo{URL: "/journal/lake-day/", Bundle: dir, photos: b.photos}
	got, err := b.renderMarkdown([]byte("![Wide](wide.jpg)\nA caption.\n\n![Square](square.jpg)"), page)
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(got, `<figure class="wide">`); n != 1 {
		t.Errorf("got %d wide figures, want 1 (the landscape photo only) in\n%s", n, got)
	}
	if !strings.Contains(got, "<figure>\n<picture>") {
		t.Errorf("square photo should be a plain figure in\n%s", got)
	}
}
