package feedback

import (
	"time"

	"github.com/JerichoDing/cogo/pkg/action"
	"github.com/JerichoDing/cogo/pkg/internal/l10n"
	"github.com/JerichoDing/cogo/pkg/lucide"
	"github.com/JerichoDing/cogo/pkg/motion"
	"github.com/JerichoDing/cogo/pkg/theme"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type ModalProps struct {
	// Title shows in the header; without one, the content starts at the top.
	Title string
	// Width is the panel's width, 520 DIPs when zero, and at most the window's less 32.
	Width float32
	// OkText labels the primary button, "OK" when empty.
	OkText string
	// CancelText labels the other button, "Cancel" when empty.
	CancelText string
	// NoFooter hides both buttons.
	NoFooter bool
	// OnOK handles confirmation. The caller closes the dialog after the action succeeds.
	OnOK func()
}

var dialogCloseTransition = ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 160 * time.Millisecond, Ease: motion.SoftEase}, Colors: true})

// Modal shows content while open is true. Cancel, the close button, Escape and a
// backdrop press close it. Confirmation calls OnOK so the caller can close the dialog
// after the action succeeds.
func Modal(open *ui.Signal[bool], p ModalProps, content func()) {
	tk := theme.SurfaceTokens()
	m := motion.Modal()

	present(open, m, tk.BgContainer.Alpha(.6), func(backdrop, panel ui.Element) {
		backdrop.Style(sty.Padding(32, 16))
		width := p.Width
		if width == 0 {
			width = 520
		}
		panel.Style(
			sty.Width(width), sty.MaxWidth(sty.Percent(100)), sty.MaxHeight(sty.Percent(100)),
			sty.Radius(12), sty.Overflow(sty.Clip), sty.Background(tk.BgElevated), sty.TextColor(tk.Text),
			sty.FontSize(tk.FontSize),
		)
		tk.Elevate(panel, theme.BoxShadow)
		panel.Children(func() {
			if p.Title != "" {
				ui.Row().Style(sty.MinHeight(48), sty.Padding(8, 56, 8, 16)).Children(func() {
					ui.Text(p.Title).Style(sty.FontSize(14), sty.FontWeight(600))
				})
			}
			ui.ScrollView().Children(func() {
				col := ui.Column().Style(sty.Padding(0, 16, 16, 16))
				if p.Title == "" {
					col.Style(sty.Padding(16))
				}
				col.Children(content)
			})
			if !p.NoFooter {
				ui.Row().Style(sty.Gap(8), sty.Padding(12, 16), sty.Justify(sty.End)).Children(func() {
					action.Button(textOr(p.CancelText, l10n.Text("cancel")), action.ButtonProps{}).OnClick(func() { open.Set(false) })
					action.Button(textOr(p.OkText, l10n.Text("ok")), action.ButtonProps{Variant: action.Primary}).OnClick(p.OnOK)
				})
			}

			dialogClose(tk, 18).Style(sty.Position(sty.Absolute), sty.Top(8), sty.Right(12), sty.Radius(12)).OnClick(func() {
				open.Set(false)
			})
		})
	})
}

func dialogClose(tk *theme.Tokens, glyph float32) ui.Element {
	b := ui.ButtonBase().Label(l10n.Text("close")).Style(
		sty.Width(32), sty.Height(32), sty.Radius(8), sty.Cursor(sty.CursorPointer),
		dialogCloseTransition,
	)

	b.Style(sty.TextColor(tk.TextTertiary), sty.Hover(sty.Background(tk.FillSecondary), sty.TextColor(tk.Text)))
	b.Children(func() { ui.Icon(lucide.X()).Style(sty.FontSize(glyph)) })
	return b
}

func textOr(s, fallback string) string {
	if s == "" {
		return fallback
	}
	return s
}
