package layout

import (
	"github.com/JerichoDing/cogo/pkg/theme"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type HeaderProps struct {
	// Logo builds the brand at the start, or in the middle of a mobile header.
	Logo func()
	// Nav builds the links after the logo, or the menu button first in a mobile header.
	Nav func()
	// Actions builds the buttons at the end, 8 DIPs apart.
	Actions func()
	// Mobile puts Nav first and lets Logo take the room left, with 12 DIPs of padding
	// instead of 24.
	Mobile bool
}

// Header is a site's 64 DIP top bar: logo, links and actions over a line.
func Header(p HeaderProps) ui.Element {
	tk := theme.SurfaceTokens()
	pad := float32(24)
	if p.Mobile {
		pad = 12
	}

	root := ui.Row().Style(
		sty.Height(64), sty.Padding(0, pad, 0, pad), sty.Align(sty.Center),
		sty.Justify(sty.SpaceBetween), sty.AlignSelf(sty.Stretch), sty.NoShrink(true),
		sty.Background(tk.BgLayout.Alpha(0.4)), sty.BorderColor(tk.BorderSecondary),
		sty.BorderWidth(0, 0, 1, 0),
	)
	slot := func(fn func()) {
		if fn != nil {
			fn()
		}
	}
	return root.Children(func() {
		if p.Mobile {
			ui.Row().Style(sty.Align(sty.Center), sty.NoShrink(true)).Children(func() { slot(p.Nav) })
			ui.Row().Style(
				sty.Align(sty.Center), sty.Grow(1), sty.Basis(0), sty.Overflow(sty.Clip),
			).Children(func() { slot(p.Logo) })
			ui.Row().Style(sty.Align(sty.Center), sty.NoShrink(true)).Children(func() { slot(p.Actions) })
			return
		}
		ui.Row().Style(sty.Align(sty.Center), sty.NoShrink(true)).Children(func() { slot(p.Logo) })
		ui.Row().Style(
			sty.Align(sty.Center), sty.Grow(1), sty.Basis(0), sty.MarginStart(48), sty.Overflow(sty.Clip),
		).Children(func() { slot(p.Nav) })
		ui.Row().Style(
			sty.Align(sty.Center), sty.Grow(1), sty.Basis(0), sty.Justify(sty.End), sty.Gap(8),
		).Children(func() { slot(p.Actions) })
	})
}

type SideNavProps struct {
	// Avatar builds the account at the top.
	Avatar func()
	// TopActions builds the buttons under the avatar, 8 DIPs apart.
	TopActions func()
	// BottomActions builds the buttons at the bottom, 4 DIPs apart.
	BottomActions func()
}

// SideNav is an app's 58 DIP rail of icon buttons along the left edge, at least 640 DIPs tall.
func SideNav(p SideNavProps) ui.Element {
	tk := theme.SurfaceTokens()

	return ui.Column().Style(
		sty.Width(58), sty.MinHeight(640), sty.AlignSelf(sty.Stretch), sty.NoShrink(true),
		sty.Padding(12, 0, 12, 0), sty.Align(sty.Center), sty.Justify(sty.SpaceBetween),
		sty.Background(tk.BgContainer), sty.BorderColor(tk.BorderSecondary),
		sty.BorderWidth(0, 1, 0, 0),
	).Children(func() {
		ui.Column().Style(sty.Align(sty.Center), sty.Gap(12)).Children(func() {
			if p.Avatar != nil {
				p.Avatar()
			}
			ui.Column().Style(sty.Align(sty.Center), sty.Gap(8)).Children(func() {
				if p.TopActions != nil {
					p.TopActions()
				}
			})
		})
		ui.Column().Style(sty.Align(sty.Center), sty.Gap(4)).Children(func() {
			if p.BottomActions != nil {
				p.BottomActions()
			}
		})
	})
}
