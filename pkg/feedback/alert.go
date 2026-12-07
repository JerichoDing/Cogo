package feedback

import (
	"time"

	"github.com/JerichoDing/cogo/pkg/internal/l10n"
	"github.com/JerichoDing/cogo/pkg/lucide"
	"github.com/JerichoDing/cogo/pkg/motion"
	"github.com/JerichoDing/cogo/pkg/theme"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type AlertType int

const (
	Info AlertType = iota
	Success
	Warning
	Error
	Secondary
)

type AlertVariant int

const (
	Soft AlertVariant = iota
	Outlined
	Plain
)

type AlertProps struct {
	// Type picks the color and icon.
	Type AlertType
	// Variant picks the surface: Soft tints it with the type's color, Outlined draws a border,
	// Plain shows no surface.
	Variant AlertVariant
	// Description shows under the title in secondary text, and makes the alert roomier.
	Description string
	// NoIcon hides the type's icon.
	NoIcon bool
	// Closed, if set, shows a close button, which sets Closed to true; the alert shows nothing
	// while it is true.
	Closed *ui.Signal[bool]
	// Selectable lets people select and copy the title and description, for a message they may
	// pass on, such as an error's details.
	Selectable bool
}

var closeTransition = ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 160 * time.Millisecond, Ease: motion.EaseOut}, Colors: true})

// Alert shows a message with the icon and color of its type.
func Alert(title string, p AlertProps) ui.Element {
	tk := theme.SurfaceTokens()
	accent, icon, share, ring := alertTone(tk, p.Type)
	detailed := p.Description != ""

	root := ui.Row().Style(
		sty.Gap(10), sty.AlignSelf(sty.Stretch), sty.Align(sty.Start), sty.Radius(tk.BorderRadius),
		sty.FontSize(14), sty.TextColor(tk.Text), motion.Collapse(),
	)
	if p.Closed != nil {
		root.Hidden(p.Closed)
	}
	switch {
	case p.Variant == Plain:
		root.Style(sty.Padding(2, 0))
	case detailed:
		root.Style(sty.Padding(12, 14))
	default:
		root.Style(sty.Padding(10, 12))
	}
	switch p.Variant {
	case Soft:
		light, dark := theme.AppearanceTokens()
		lightAccent, _, _, _ := alertTone(light, p.Type)
		darkAccent, _, _, _ := alertTone(dark, p.Type)
		tint := sty.LightDark(theme.Mix(light.BgContainer, lightAccent, share), theme.Mix(dark.BgContainer, darkAccent, share))
		root.Style(sty.Background(tint), sty.Shadow(sty.BoxShadow{Inset: true, Spread: 1, Color: accent.Alpha(ring)}))
	case Outlined:
		root.Style(sty.Shadow(sty.BoxShadow{Inset: true, Spread: 1, Color: tk.BorderSecondary}))
	}

	root.Children(func() {
		if !p.NoIcon {
			glyph := float32(16)
			if detailed {
				glyph = 18
			}
			ui.Row().Style(sty.Height(20), sty.Align(sty.Center), sty.NoShrink(true)).Children(func() {
				ui.Icon(icon()).Style(sty.FontSize(glyph), sty.TextColor(accent))
			})
		}
		ui.Column().Style(sty.Grow(1), sty.MinWidth(0)).Children(func() {
			heading := ui.Text(title).Style(sty.FontWeight(500), sty.LineHeight(20.0/14))
			if p.Selectable {
				heading.Selectable()
			}
			if detailed {
				description := ui.Text(p.Description).Style(
					sty.FontSize(13), sty.LineHeight(20.0/13), sty.TextColor(tk.TextSecondary),
				)
				if p.Selectable {
					description.Selectable()
				}
			}
		})

		if p.Closed != nil {
			closeButton(tk).OnClick(func() { p.Closed.Set(true) })
		}
	})
	return root
}

func alertTone(tk *theme.Tokens, t AlertType) (accent sty.Color, icon func() *ui.SVG, share, ring float32) {
	switch t {
	case Success:
		return tk.Success, lucide.CircleCheck, 0.05, 0.14
	case Warning:
		return tk.Warning, lucide.TriangleAlert, 0.05, 0.14
	case Error:
		return tk.Error, lucide.CircleX, 0.05, 0.14
	case Secondary:
		return tk.TextSecondary, lucide.TriangleAlert, 0.04, 0.12
	}
	return tk.Info, lucide.Info, 0.05, 0.14
}

func closeButton(tk *theme.Tokens) ui.Element {
	b := ui.ButtonBase().Label(l10n.Text("close")).Style(
		sty.Width(32), sty.Height(32), sty.Radius(tk.BorderRadiusSM), sty.Margin(-6, -4, -6, 0),
		sty.NoShrink(true), sty.Cursor(sty.CursorPointer), closeTransition,
	)

	b.Style(
		sty.TextColor(tk.TextTertiary),
		sty.Hover(sty.Background(tk.FillTertiary), sty.TextColor(tk.Text)),
		sty.Pressed(sty.Scale(.96)),
	)
	b.Children(func() { ui.Icon(lucide.X()).Style(sty.FontSize(16)) })
	return b
}
