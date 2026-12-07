package main

import (
	"github.com/JerichoDing/cogo/pkg/action"
	"github.com/JerichoDing/cogo/pkg/lucide"
	"github.com/JerichoDing/cogo/pkg/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func contentCard() {
	tk := theme.SurfaceTokens()
	key := state.current()
	r := routeOf(key)
	ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Background(tk.BgContainer), s.BorderWidth(0, 0, 0, 1), s.BorderColor(tk.BorderSecondary), s.Overflow(s.Clip)).
		Children(func() {
			ui.Row().Style(s.Height(48), s.NoShrink(true), s.Padding(8), s.Gap(4), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
				ui.Row().Style(s.Gap(2), s.Align(s.Center)).Children(func() {
					if r.header != nil {
						r.header()
					}
				})
				ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
					action.ActionIcon(lucide.SlidersHorizontal(), small(tr().HeaderCustomize()))
				})
			})
			ui.ScrollView().Key("page-"+key).Style(s.Grow(1), s.Basis(0)).Children(func() { r.view() })
		})
}
