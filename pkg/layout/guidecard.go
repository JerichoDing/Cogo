package layout

import (
	"github.com/JerichoDing/cogo/pkg/action"
	"github.com/JerichoDing/cogo/pkg/internal/l10n"
	"github.com/JerichoDing/cogo/pkg/lucide"
	"github.com/JerichoDing/cogo/pkg/theme"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type GuideCardProps struct {
	// Title and Desc are what the card says, the title bold above the description.
	Title, Desc string
	// Cover is a picture across the top of the card, CoverWidth wide (the card's width when
	// zero) and CoverHeight tall (its own height when zero).
	Cover                   ui.ImageSource
	CoverWidth, CoverHeight float32
	// Variant picks the surface: Filled is a soft gradient, Outlined a border, Borderless none.
	Variant BlockVariant
	// Shadow lifts the card with a soft shadow.
	Shadow bool
	// NoClose leaves out the close button.
	NoClose bool
	// OnClose runs when the close button hides the card.
	OnClose func()
}

// GuideCard is a dismissible tip, as a feature's introduction: a cover, a title and a
// description; the close button hides it for good.
func GuideCard(p GuideCardProps) ui.Element {
	tk := theme.SurfaceTokens()

	root := ui.Column().Style(sty.Radius(tk.BorderRadiusLG), sty.Overflow(sty.Clip))

	closed := ui.NewSignal(false)
	root.Hidden(closed)
	switch p.Variant {
	case BlockOutlined:
		root.Style(sty.BorderWidth(1), sty.BorderColor(tk.BorderSecondary), sty.Background(tk.BgContainer))
	case BlockBorderless:
	default:
		ui.Effect(func() {
			tk := theme.TokensOf()
			from, to := tk.FillQuaternary, tk.FillTertiary
			if tk.Dark {
				from, to = to, from
			}

			root.Style(ui.GradientFill(ui.LinearGradient{Angle: 180, From: from, To: to}))
		})
	}
	if p.Shadow {
		tk.Elevate(root, theme.BoxShadowSecondary)
	}
	return root.Children(func() {
		if p.Cover != nil {
			img := ui.Image(func() ui.ImageSource { return p.Cover }).Fit(ui.Cover).Style(sty.AlignSelf(sty.Center))
			if p.CoverWidth > 0 {
				img.Style(sty.Width(p.CoverWidth))
			} else {
				img.Style(sty.Width(sty.Fill), sty.AlignSelf(sty.Stretch))
			}
			if p.CoverHeight > 0 {
				img.Style(sty.Height(p.CoverHeight))
			}
		}
		ui.Column().Style(sty.Padding(16), sty.Gap(8)).Children(func() {
			if p.Title != "" {
				ui.Text(p.Title).Style(sty.FontSize(16), sty.FontWeight(700))
			}
			if p.Desc != "" {
				ui.Text(p.Desc).Style(sty.TextColor(tk.TextDescription))
			}
		})
		if !p.NoClose {
			action.ActionIcon(lucide.X(), action.ActionIconProps{Size: theme.Small}).Label(l10n.Text("close")).Style(
				sty.Position(sty.Absolute), sty.Top(8), sty.Right(8),
			).OnClick(func() {
				closed.Set(true)
				if p.OnClose != nil {
					p.OnClose()
				}
			})
		}
	})
}
