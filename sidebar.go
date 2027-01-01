package main

import (
	"cmp"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/FanSoftLab/mdman/locales"
)

// sidebar shows the Markdown files of a folder.
type sidebar struct {
	app     *app
	roots   *ui.Signal[[]*node]
	open    *ui.Set[string]
	chosen  *ui.Signal[string]
	version *ui.Signal[int] // goes up when the folder is to be read again
	dirs    map[string][]*node
}

// node is a file or a folder.
type node struct {
	path string
	dir  bool
}

func newSidebar(a *app) *sidebar {
	return &sidebar{
		app: a, roots: ui.NewSignalFunc[[]*node](nil, slices.Equal), open: ui.NewSet[string](),
		chosen: ui.NewSignal(""), version: ui.NewSignal(0), dirs: map[string][]*node{},
	}
}

// listFolder returns the folders and the Markdown files in dir, folders first.
// Hidden ones are left out.
func listFolder(dir string) ([]*node, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var nodes []*node
	for _, e := range entries {
		path := filepath.Join(dir, e.Name())
		isDir := e.IsDir()
		if e.Type()&os.ModeSymlink != 0 {
			info, err := os.Stat(path)
			isDir = err == nil && info.IsDir()
		}
		if strings.HasPrefix(e.Name(), ".") || !isDir && !isMarkdown(path) {
			continue
		}
		nodes = append(nodes, &node{path, isDir})
	}
	slices.SortFunc(nodes, func(x, y *node) int {
		if x.dir != y.dir {
			if x.dir {
				return -1
			}

			return 1
		}

		return cmp.Or(cmp.Compare(strings.ToLower(x.path), strings.ToLower(y.path)), cmp.Compare(x.path, y.path))
	})

	return nodes, nil
}

// children reads a folder the first time it is open.
func (b *sidebar) children(n *node) []*node {
	if !n.dir {
		return nil
	}
	if kids, read := b.dirs[n.path]; read {
		return kids
	}
	kids, err := listFolder(n.path)
	if err != nil {
		kids = nil // a folder that cannot be read shows as an empty one
	}
	b.dirs[n.path] = kids

	return kids
}

// refresh reads the folder again. Folders that are open stay open.
func (b *sidebar) refresh() {
	clear(b.dirs)
	dir := b.app.settings.workspace.Peek()
	var roots []*node
	if dir != "" {
		var err error
		if roots, err = listFolder(dir); err != nil {
			b.app.fail(locales.FailFolder(), err)
		}
	}
	b.roots.Set(roots)
	b.version.Set(b.version.Peek() + 1)
}

func (b *sidebar) openFolder(dir string) {
	if abs, err := filepath.Abs(dir); err == nil {
		dir = abs
	}
	b.app.settings.workspace.Set(dir)
	b.app.settings.sidebar.Set(true)
}

func (b *sidebar) choose() {
	opts := mygo.OpenDialogOptions{
		Parent: b.app.win, Title: locales.OpenFolder(), DefaultPath: b.app.settings.workspace.Peek(), Directory: true,
	}
	go func() {
		dirs, err := mygo.Dialog.Open(opts)
		b.app.ctx.Post(func() {
			if err != nil {
				b.app.fail(locales.FailFolder(), err)
			}
			if len(dirs) > 0 {
				b.openFolder(dirs[0])
			}
		})
	}()
}

var (
	sidePane  = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Stretch), s.Background(s.Palette.Surface))
	sideHead  = s.Of(s.Padding(6, 8, 6, 12), s.Gap(4), s.Align(s.Center))
	sideTitle = s.Of(s.FontWeight(s.Bold), s.SingleLine(true), s.Grow(1), s.MinWidth(0), s.Shrink(1))
	sideEmpty = s.Of(s.Padding(16, 12), s.Gap(10), s.Align(s.Start))
	rowIcon   = s.Of(s.Width(14), s.Height(14), s.Margin(0, 7, 0, 0), s.NoShrink(true), s.TextColor(s.Palette.TextMuted))
	rowName   = s.Of(s.SingleLine(true), s.MinWidth(0), s.Shrink(1), s.FontSize(13))
)

func (b *sidebar) view() {
	a := b.app
	ui.Watch(a.settings.workspace.Get, func(_, _ string) { b.refresh() })
	ui.Watch(func() string { return a.current.Get().path.Get() }, func(path, _ string) { b.chosen.Set(path) })

	ui.Column().Style(sidePane).Label(locales.Explorer).OnHover(a.leave(a.showSide)).Children(func() {
		ui.Row().Style(sideHead).Children(func() {
			ui.Text(func() string {
				if dir := a.settings.workspace.Get(); dir != "" {
					return filepath.Base(dir)
				}

				return locales.Explorer()
			}).Style(sideTitle).Tooltip(a.settings.workspace.Get)
			iconButton(iconFolder, locales.OpenFolder).OnClick(b.choose)
			iconButton(iconRefresh, locales.Refresh).OnClick(b.refresh)
		})
		ui.Show(func() bool { return a.settings.workspace.Get() == "" || len(b.roots.Get()) == 0 }, func() {
			ui.Column().Style(sideEmpty).Children(func() {
				ui.Show(func() bool { return a.settings.workspace.Get() == "" }, func() {
					ui.Text(locales.NoFolderHint).Style(small)
					ui.Button(locales.OpenFolder).OnClick(b.choose)
				}, func() {
					ui.Text(locales.EmptyFolder).Style(small)
				})
			})
		}, func() {
			ui.Dynamic(func() {
				b.version.Get()
				b.tree()
			})
		})
	})
}

func (b *sidebar) tree() {
	a := b.app
	name := func(n *node) string { return filepath.Base(n.path) }
	openNode := func(n *node) {
		if !n.dir {
			a.load(n.path, "")
		}
	}
	ui.Tree(b.roots, func(n *node) string { return n.path }, b.children, func(n *node, r ui.TreeRow) {
		icon := iconFile
		if n.dir {
			icon = iconFolder
		}
		ui.Icon(icon).Style(rowIcon)
		ui.Text(name(n)).Style(rowName, s.Grow(1)).Tooltip(n.path)
		r.Element().Style(s.When(r.Selected, tocActive))
		r.Element().OnClick(func() {
			if n.dir {
				r.Toggle()
				return
			}
			openNode(n)
		})
	}).Expanded(b.open).Select(b.chosen).OnActivate(openNode).RowLabel(name).RowHeight(28).
		Label(locales.Explorer()).Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill))
}
