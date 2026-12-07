package form

import (
	"time"

	"github.com/JerichoDing/cogo/pkg/action"
	"github.com/JerichoDing/cogo/pkg/internal/l10n"
	"github.com/JerichoDing/cogo/pkg/lucide"
	"github.com/JerichoDing/cogo/pkg/motion"
	"github.com/JerichoDing/cogo/pkg/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type FooterTexts struct {
	// Submit, Reset and Unsaved replace "Submit", "Reset" and "Unsaved changes".
	Submit, Reset, Unsaved string
}

type SubmitFooterProps struct {
	// Float shows the footer as a pill floating at the bottom of the window while the form has
	// unsaved changes, as in a settings page.
	Float bool
	// NoReset hides the Reset button.
	NoReset bool
	// OnReset runs after Reset puts the values back.
	OnReset func()
	Texts   FooterTexts
}

var floatFade = ui.Animation{Duration: 100 * time.Millisecond, Ease: motion.EaseOut}

// SubmitFooter shows the form's Submit button and, while it has unsaved changes, a notice and a
// Reset button.
func SubmitFooter(f Host, p SubmitFooterProps) ui.Element {
	tk := theme.SurfaceTokens()
	h := f.formHost()
	texts := p.Texts
	if texts.Submit == "" {
		texts.Submit = l10n.Text("submit")
	}
	if texts.Reset == "" {
		texts.Reset = l10n.Text("reset")
	}
	if texts.Unsaved == "" {
		texts.Unsaved = l10n.Text("formUnsaved")
	}
	isDirty := func() bool { return h.dirty != nil && h.dirty() }
	content := func(round bool) {
		ui.Show(isDirty, func() {
			ui.Icon(lucide.Info()).Style(s.FontSize(12), s.TextColor(tk.TextDescription), s.Margin(0, 0, 0, 8))
			unsaved := ui.Text(texts.Unsaved).Style(s.FontSize(12), s.TextColor(tk.TextDescription), s.NoShrink(true))
			if p.Float {
				unsaved.Style(s.Margin(0, 16, 0, 0))
			} else {
				unsaved.Style(s.Margin(0, 4, 0, 0))
			}
		})
		ui.Show(func() bool { return !p.NoReset && isDirty() }, func() {
			b := action.Button(texts.Reset, action.ButtonProps{Variant: action.Filled})
			if round {
				b.Style(s.Radius(999))
			}
			b.OnClick(func() {
				if h.reset != nil {
					h.reset()
					if p.OnReset != nil {
						p.OnReset()
					}
				}
			})
		})
		b := action.Button(texts.Submit, action.ButtonProps{Variant: action.Primary})
		if round {
			b.Style(s.Radius(999))
		}
		b.OnClick(func() {
			if h.submit != nil {
				h.submit()
			}
		})
	}
	if !p.Float {
		return ui.Row().Style(s.Gap(8), s.Align(s.Center), s.Justify(s.End), s.AlignSelf(s.Stretch)).Children(func() { content(false) })
	}
	host := ui.Box().Style(s.Width(0), s.Height(0))
	ui.Show(isDirty, func() {
		ui.Overlay(func() {
			ui.Row().Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Bottom(24), s.Justify(s.Center)).Children(func() {
				pill := ui.Row().Style(s.Gap(8), s.Align(s.Center), s.Padding(8), s.Radius(48), s.BorderWidth(1), s.BorderColor(tk.BorderSecondary), s.Background(tk.BgContainer), ui.Animate(&ui.Transition{Animation: floatFade, Pose: true, Opacity: true}), s.Enter(s.Opacity(0), s.Translate(0, 20)), s.Exit(s.Opacity(0), s.Translate(0, 20)))
				tk.Elevate(pill, theme.BoxShadowSecondary)
				pill.Children(func() { content(true) })
			})
		})
	})
	return host
}
