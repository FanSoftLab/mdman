package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/FanSoftLab/mdman/locales"
)

// manyTabs is how many tabs there are before a menu lists them.
const manyTabs = 3

var (
	tabBar   = s.Of(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.Gap(4), s.Align(s.Center))
	tabList  = s.Of(s.Gap(4), s.MinWidth(0), s.Shrink(1), s.Align(s.Center), s.Overflow(s.ScrollX))
	tabStyle = s.Of(s.Gap(6), s.Height(30), s.Padding(0, 4, 0, 12), s.Align(s.Center), s.MinWidth(90), s.Shrink(1),
		s.BorderWidth(1), s.BorderColor(s.Transparent), s.Cursor(s.CursorPointer),
		s.Radius(6), s.TextColor(s.Palette.TextMuted), s.Hover(s.TextColor(s.Palette.Text), s.Background(s.Palette.SurfaceHover)))
	tabFront = s.Of(s.Background(s.Palette.Background), s.TextColor(s.Palette.Text), s.BorderColor(s.Palette.Border))
	tabName  = s.Of(s.Grow(1), s.FontSize(13), s.SingleLine(true), s.MinWidth(0), s.Shrink(1))
	tabClose = s.Of(s.Padding(0, 6), s.Radius(4), s.NoShrink(true), s.TextColor(s.Palette.TextMuted),
		s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)))
)

func (a *app) tabs() {
	ui.Row().Style(tabBar).Children(func() {
		ui.Row().Style(tabList).Label(locales.Tabs).ScrollbarAxes(false, false).Children(func() {
			ui.For(a.docs, func(d *doc) *doc { return d }, a.tab)
		})
		ui.Text("+").Style(tabClose, s.Padding(3, 9), s.FontSize(16)).Role(ui.RoleButton).
			Label(locales.NewTab).Tooltip(locales.NewTab).OnClick(a.newFile)
		ui.Show(func() bool { return len(a.docs.Get()) > manyTabs }, func() {
			iconButton(iconDown, locales.AllTabs).PopoverMenuButton(func(m *ui.Menu) {
				for _, d := range a.docs.Peek() {
					m.Item(d.title()).Checked(d == a.doc()).OnClick(func() { a.current.Set(d) })
				}
			})
		})
	})
}

func (a *app) tab(d *doc) {
	front := func() bool { return a.current.Get() == d }
	tab := ui.Row().Style(tabStyle, s.When(front, tabFront), s.Dynamic(func() s.Attr {
		if a.ctx.Size().Get().Width < 1100 {
			return s.MaxWidth(120)
		}

		return s.MaxWidth(200)
	})).
		Tooltip(func() string { return shortPath(d.path.Get()) }).
		OnClick(func() { a.current.Set(d) }).
		OnPointer(func(e ui.PointerEvent) {
			if e.Kind == ui.PointerPress && e.Button == 2 {
				a.close(d)
			}
		}).
		Children(func() {
			ui.Text(d.title).Style(tabName)
			ui.Text("×").Style(tabClose).Role(ui.RoleButton).
				Label(func() string { return locales.CloseNamed(d.name()) }).
				OnClick(func() { a.close(d) })
		})
	ui.Watch(front, func(on, _ bool) {
		if on { // it may be among the tabs that do not fit
			a.ctx.Post(func() {
				if tab.Valid() {
					tab.ScrollIntoView(ui.ScrollIntoViewOptions{})
				}
			})
		}
	})
}
