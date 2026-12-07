package site

import (
	"fmt"
	"html"
	"strconv"
	"strings"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/util"
)

// A mosaic is a paragraph of two or more images, one per line, with no blank
// lines between. Any lines after the last image caption the whole mosaic:
//
//	![Longleaf pines over the road](pines.jpg)
//	![Saw palmetto in the shade](palmetto.jpg)
//	![A burnt stump](stump.jpg)
//	The pine savanna, on the drive out.
//
// It's laid out as justified rows that keep each photo's shape, and each photo
// links to its largest size. assets/js/lightbox.js turns those links into a
// full-screen viewer; without it they still open the photo.

var (
	kindMosaic     = ast.NewNodeKind("Mosaic")
	kindMosaicItem = ast.NewNodeKind("MosaicItem")
)

type mosaicNode struct{ ast.BaseBlock }

func (n *mosaicNode) Kind() ast.NodeKind { return kindMosaic }
func (n *mosaicNode) Dump(src []byte, level int) {
	ast.DumpHelper(n, src, level, nil, nil)
}

// mosaicItemNode is one photo in a mosaic: a link to its largest size, around
// the image (or the <picture> holding it).
type mosaicItemNode struct {
	ast.BaseInline
	href  string
	ratio float64 // width / height, for the layout; 1 when the size isn't known
}

func (n *mosaicItemNode) Kind() ast.NodeKind { return kindMosaicItem }
func (n *mosaicItemNode) Dump(src []byte, level int) {
	ast.DumpHelper(n, src, level, nil, nil)
}

// imageIn returns the image n is, or holds when it's a <picture>, or nil.
func imageIn(n ast.Node) *ast.Image {
	switch n := n.(type) {
	case *ast.Image:
		return n
	case *pictureNode:
		img, _ := n.FirstChild().(*ast.Image)
		return img
	}
	return nil
}

// toMosaic replaces p with a mosaic when it's two or more images, each alone on
// its line, and reports whether it did.
func toMosaic(p *ast.Paragraph, src []byte) bool {
	var items []ast.Node
	n := p.FirstChild()
	for n != nil && imageIn(n) != nil {
		items = append(items, n)
		next := n.NextSibling()
		if next == nil {
			n = nil
			break
		}
		t, ok := next.(*ast.Text)
		if !ok || !t.SoftLineBreak() || len(strings.TrimSpace(string(t.Value(src)))) > 0 {
			return false // text on the image's line: not a mosaic
		}
		n = next.NextSibling()
	}
	if len(items) < 2 {
		return false
	}

	fig := &mosaicNode{}
	p.Parent().ReplaceChild(p.Parent(), p, fig)
	var caption []ast.Node
	for ; n != nil; n = n.NextSibling() {
		caption = append(caption, n)
	}
	for _, item := range items {
		img := imageIn(item)
		wrap := &mosaicItemNode{href: string(img.Destination), ratio: imageRatio(img)}
		wrap.AppendChild(wrap, item)
		fig.AppendChild(fig, wrap)
	}
	if len(caption) > 0 {
		fc := &figcaptionNode{}
		for _, c := range caption {
			fc.AppendChild(fc, c)
		}
		fig.AppendChild(fig, fc)
	}
	return true
}

// imageRatio is img's width over its height, from the attributes usePhoto set,
// or 1 for an image whose size isn't known.
func imageRatio(img *ast.Image) float64 {
	attr := func(name string) float64 {
		v, ok := img.AttributeString(name)
		if !ok {
			return 0
		}
		var s string
		switch v := v.(type) {
		case string:
			s = v
		case []byte:
			s = string(v)
		}
		f, _ := strconv.ParseFloat(s, 64)
		return f
	}
	w, h := attr("width"), attr("height")
	if w <= 0 || h <= 0 {
		return 1
	}
	return w / h
}

type mosaicRenderer struct{}

func (mosaicRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(kindMosaic, func(w util.BufWriter, _ []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			w.WriteString("\n</figure>\n")
			return ast.WalkContinue, nil
		}
		w.WriteString("<figure class=\"mosaic\">\n<div class=\"mosaic-grid\">")
		return ast.WalkContinue, nil
	})
	reg.Register(kindMosaicItem, func(w util.BufWriter, _ []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			w.WriteString("</a>")
			// Close the grid after the last photo, before any caption.
			if _, ok := n.NextSibling().(*mosaicItemNode); !ok {
				w.WriteString("</div>")
			}
			return ast.WalkContinue, nil
		}
		item := n.(*mosaicItemNode)
		fmt.Fprintf(w, "\n<a class=\"mosaic-item\" href=\"%s\" style=\"--ratio: %.4f\">",
			html.EscapeString(item.href), item.ratio)
		return ast.WalkContinue, nil
	})
}
