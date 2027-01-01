package main

import (
	"context"
	"crypto/rand"
	_ "embed"
	"encoding/base64"
	"errors"
	"fmt"
	"html"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/caelyreth/untie"
	"github.com/caelyreth/untie/render"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/markdown/parser"
	nethtml "golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"github.com/FanSoftLab/mdman/locales"
)

// pageLife is how long the page to print can be loaded.
const pageLife = time.Minute

//go:embed print.css
var printStyle string

// print opens the document in the browser, which prints it or saves it as a PDF.
// The page is served by mdman itself, for this computer alone and under an address
// that cannot be guessed: a browser in a sandbox cannot read a file of ours.
func (a *app) print() {
	d := a.doc()
	job := printJob{
		title: ui.Untrack(d.name), text: d.editor.Buffer.Snapshot().String(), dir: d.dir(),
		look: ui.Untrack(a.settings.look), remote: a.remote,
	}
	if !isMarkdown(d.path.Peek()) {
		job.text = "```\n" + strings.ReplaceAll(job.text, "```", "` ` `") + "\n```"
	}
	go func() {
		err := servePage(job, mygo.Shell.OpenExternal)
		if err != nil {
			a.ctx.Post(func() { a.fail(locales.FailPrint(), err) })
		}
	}()
}

// servePage serves the page of job once show has been given its address, and
// returns when it is no longer needed.
func servePage(job printJob, show func(address string) error) error {
	nonce, token := rand.Text(), rand.Text()
	page := job.page(nonce)
	var lc net.ListenConfig
	ln, err := lc.Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	srv := &http.Server{ReadHeaderTimeout: 5 * time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/"+token || r.Method != http.MethodGet {
			http.NotFound(w, r)
			return
		}
		h := w.Header()
		h.Set("Content-Type", "text/html; charset=utf-8")
		h.Set("Content-Security-Policy", "default-src 'none'; img-src data:; style-src 'unsafe-inline'; script-src 'nonce-"+nonce+"'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Cache-Control", "no-store")
		_, _ = w.Write([]byte(page))
	})}
	stop := time.AfterFunc(pageLife, func() { _ = srv.Close() })
	defer stop.Stop()

	opened := make(chan error, 1)
	go func() {
		err := show("http://" + ln.Addr().String() + "/" + token)
		if err != nil {
			_ = srv.Close()
		}
		opened <- err
	}()
	if err := srv.Serve(ln); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	select {
	case err := <-opened:
		return err
	default:
		return nil // the browser is still starting
	}
}

// printJob is a document on its way to paper.
type printJob struct {
	title, text, dir string
	look             options
	remote           *remoteImages
}

// page returns the document as a page of HTML with everything in it.
func (j printJob) page(nonce string) string {
	ext := parser.Extensions(extensions)
	if !j.look.Math {
		ext = noMath
	}
	d := parser.New(ext)
	d.Set(j.text)
	return "<!doctype html>\n<html lang=\"" + html.EscapeString(i18n.Locale()) + "\"><head><meta charset=\"utf-8\"><title>" + html.EscapeString(j.title) +
		"</title><style>" + printStyle + "</style></head>\n<body>" + j.body(d.HTML()) +
		"<script nonce=\"" + nonce + "\">addEventListener('load', () => print())</script></body></html>\n"
}

// dropped are the elements that have no place on paper, with all inside them.
var dropped = []atom.Atom{
	atom.Script, atom.Iframe, atom.Frame, atom.Frameset, atom.Object, atom.Embed, atom.Applet, atom.Link, atom.Meta, atom.Base,
	atom.Style, atom.Template, atom.Noscript, atom.Form, atom.Button, atom.Select, atom.Textarea, atom.Audio, atom.Video, atom.Svg, atom.Math,
}

// body makes the HTML of the document safe, and puts its pictures, formulas and
// diagrams into it.
func (j printJob) body(source string) string {
	nodes, err := nethtml.ParseFragment(strings.NewReader(source), &nethtml.Node{Type: nethtml.ElementNode, Data: "body", DataAtom: atom.Body})
	if err != nil {
		return "<pre>" + html.EscapeString(j.text) + "</pre>"
	}
	root := &nethtml.Node{Type: nethtml.ElementNode, Data: "main", DataAtom: atom.Main}
	for _, n := range nodes {
		root.AppendChild(n)
	}
	j.clean(root, map[string]int{})

	var b strings.Builder
	if err := nethtml.Render(&b, root); err != nil {
		return "<pre>" + html.EscapeString(j.text) + "</pre>"
	}

	return b.String()
}

func (j printJob) clean(n *nethtml.Node, slugs map[string]int) {
	for kid := n.FirstChild; kid != nil; {
		next := kid.NextSibling
		switch {
		case kid.Type == nethtml.CommentNode || kid.Type == nethtml.ElementNode && (slices.Contains(dropped, kid.DataAtom) || kid.Namespace != ""):
			n.RemoveChild(kid)
		case kid.Type == nethtml.ElementNode:
			j.element(kid, slugs)
			j.clean(kid, slugs)
		}
		kid = next
	}
}

func (j printJob) element(n *nethtml.Node, slugs map[string]int) {
	class := attribute(n, "class")
	n.Attr = slices.DeleteFunc(n.Attr, func(at nethtml.Attribute) bool {
		key := strings.ToLower(at.Key)
		return strings.HasPrefix(key, "on") || key == "srcset" || key == "background" || key == "ping" ||
			key == "href" && !safeLink(at.Val)
	})
	switch {
	case n.DataAtom == atom.Img:
		j.picture(n)
	case strings.HasPrefix(class, "math "):
		j.formula(n, strings.HasSuffix(class, "display"))
	case n.DataAtom == atom.Pre && n.FirstChild != nil && attribute(n.FirstChild, "class") == "language-mermaid" && j.look.Mermaid:
		if svg, err := renderDiagram(diagramKey{code: textOf(n)}); err == nil {
			become(n, atom.P, svgPicture(svg, locales.Diagram(), "", "diagram"))
		}
	case n.DataAtom == atom.Pre && n.FirstChild != nil && attribute(n.FirstChild, "class") == "language-math" && j.look.Math:
		j.formula(n, true)
	case n.DataAtom == atom.Details:
		if attribute(n, "open") == "" {
			n.Attr = append(n.Attr, nethtml.Attribute{Key: "open"})
		}
	case len(n.Data) == 2 && n.Data[0] == 'h' && n.Data[1] >= '1' && n.Data[1] <= '6' && attribute(n, "id") == "":
		slug := markdown.Slug(textOf(n))
		name := slug
		if k := slugs[slug]; k > 0 {
			name = fmt.Sprintf("%s-%d", slug, k)
		}
		slugs[slug]++
		n.Attr = append(n.Attr, nethtml.Attribute{Key: "id", Val: name})
	}
}

func safeLink(link string) bool {
	u, err := url.Parse(strings.TrimSpace(link))
	if err != nil {
		return false
	}
	switch strings.ToLower(u.Scheme) {
	case "http", "https", "mailto":
		return true
	case "":
		return strings.HasPrefix(link, "#") // other files are not beside the page
	}

	return false
}

// picture puts the picture of an <img> into the page, or its description.
func (j printJob) picture(n *nethtml.Node) {
	src := attribute(n, "src")
	data, err := j.pictureData(src)
	if err != nil {
		alt := attribute(n, "alt")
		n.Type, n.Data, n.DataAtom, n.Attr = nethtml.TextNode, "["+alt+"]", 0, nil
		if alt == "" {
			n.Data = "[" + locales.ImageAlt() + "]"
		}

		return
	}
	for i := range n.Attr {
		if n.Attr[i].Key == "src" {
			n.Attr[i].Val = data
		}
	}
}

func (j printJob) pictureData(src string) (string, error) {
	var data []byte
	var err error
	switch {
	case src == "":
		return "", errNotPicture
	case isRemote(src):
		if !j.look.RemoteImages {
			return "", errNotPicture
		}
		data, err = j.remote.fetch(src)
	case strings.HasPrefix(src, "data:image/"):
		return src, nil
	default:
		path, _, ok := localLink(src)
		if !ok || isNetworkPath(path) || j.dir == "" {
			return "", errNotPicture
		}
		if !filepath.IsAbs(path) {
			path = filepath.Join(j.dir, filepath.FromSlash(path))
		}
		info, statErr := os.Stat(path)
		if statErr != nil {
			return "", statErr
		}
		if !info.Mode().IsRegular() || info.Size() > maxPicture {
			return "", errNotPicture
		}
		data, err = os.ReadFile(path)
	}
	if err != nil {
		return "", err
	}
	kind := http.DetectContentType(data)
	if !strings.HasPrefix(kind, "image/") {
		// An SVG has no mark of its own: it is one when it can be drawn.
		if _, err := ui.ParseSVG(data); err != nil {
			return "", errNotPicture
		}
		kind = "image/svg+xml"
	}

	return "data:" + kind + ";base64," + base64.StdEncoding.EncodeToString(data), nil
}

// formula replaces the TeX in n with a picture, unless it has a mistake.
func (j printJob) formula(n *nethtml.Node, display bool) {
	const size = 16
	tex, mode, kind := strings.TrimSpace(textOf(n)), untie.Inline, atom.Span
	if display {
		mode, kind = untie.Display, atom.P
	}
	if n.Parent != nil && n.DataAtom == atom.Span {
		kind = atom.Span // of a paragraph, where no other one can be
	}
	box := layoutMath(tex, mode, size)
	if box == nil {
		return
	}
	b := box.Bounds()
	look := fmt.Sprintf("width:%.3fem;height:%.3fem;vertical-align:%.3fem", b.Width/size, b.Height/size, -(b.Y+b.Height)/size)
	class := "formula"
	if display {
		class = "formula display"
	}
	become(n, kind, svgPicture(mathSVG(box), tex, look, class))
}

// mathSVG draws box as an SVG.
func mathSVG(box *untie.Box) []byte {
	b := box.Bounds()
	var svg strings.Builder
	fmt.Fprintf(&svg, `<svg xmlns="http://www.w3.org/2000/svg" width="%.3f" height="%.3f" viewBox="%.3f %.3f %.3f %.3f">`, b.Width, b.Height, b.X, b.Y, b.Width, b.Height)
	_ = render.Walk(box, func(c render.Command) error {
		fill := "#000"
		if c.Paint.HasExplicit {
			e := c.Paint.Explicit
			fill = fmt.Sprintf("rgba(%d,%d,%d,%.3f)", e.R, e.G, e.B, float32(e.A)/255)
		}
		if c.Kind == render.CommandRule {
			fmt.Fprintf(&svg, `<rect x="%.3f" y="%.3f" width="%.3f" height="%.3f" fill="%s"/>`, c.Rect.X, c.Rect.Y, c.Rect.Width, c.Rect.Height, fill)
			return nil
		}
		svg.WriteString(`<path fill="` + fill + `" d="`)
		for _, g := range c.Path.Segments {
			n := 0
			switch g.Op {
			case untie.SegMoveTo:
				svg.WriteByte('M')
				n = 1
			case untie.SegLineTo:
				svg.WriteByte('L')
				n = 1
			case untie.SegQuadTo:
				svg.WriteByte('Q')
				n = 2
			case untie.SegCubeTo:
				svg.WriteByte('C')
				n = 3
			case untie.SegClose:
				svg.WriteByte('Z')
			}
			for _, q := range g.Points[:n] {
				fmt.Fprintf(&svg, "%.3f %.3f ", c.At.X+q.X*c.Em, c.At.Y+q.Y*c.Em)
			}
		}
		svg.WriteString(`"/>`)

		return nil
	})
	svg.WriteString("</svg>")

	return []byte(svg.String())
}

func svgPicture(svg []byte, alt, look, class string) *nethtml.Node {
	n := &nethtml.Node{Type: nethtml.ElementNode, Data: "img", DataAtom: atom.Img, Attr: []nethtml.Attribute{
		{Key: "class", Val: class}, {Key: "alt", Val: alt},
		{Key: "src", Val: "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString(svg)},
	}}
	if look != "" {
		n.Attr = append(n.Attr, nethtml.Attribute{Key: "style", Val: look})
	}

	return n
}

// become makes n an element of kind with nothing but picture in it. The picture is
// marked as done: it is not one of the document.
func become(n *nethtml.Node, kind atom.Atom, picture *nethtml.Node) {
	for n.FirstChild != nil {
		n.RemoveChild(n.FirstChild)
	}
	n.Data, n.DataAtom, n.Attr = kind.String(), kind, nil
	n.AppendChild(picture)
}

func attribute(n *nethtml.Node, key string) string {
	for _, at := range n.Attr {
		if at.Key == key {
			return at.Val
		}
	}

	return ""
}

func textOf(n *nethtml.Node) string {
	if n.Type == nethtml.TextNode {
		return n.Data
	}
	var b strings.Builder
	for kid := n.FirstChild; kid != nil; kid = kid.NextSibling {
		b.WriteString(textOf(kid))
	}

	return b.String()
}
