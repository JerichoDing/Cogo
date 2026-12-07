package feedback

import (
	"strconv"
	"time"

	"github.com/JerichoDing/cogo/pkg/theme"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type BadgeStatus int

const (
	BadgeDefault BadgeStatus = iota
	BadgeSuccess
	BadgeProcessing
	BadgeError
	BadgeWarning
)

type BadgeProps struct {
	// Count shows on the top right corner of the content; zero hides it unless ShowZero.
	Count int
	// OverflowCount caps the count shown, as "99+": 99 when zero.
	OverflowCount int
	// ShowZero shows a count of zero.
	ShowZero bool
	// Dot shows an 8 DIP dot instead of the count.
	Dot bool
	// Small makes the count 14 DIPs tall instead of 18.
	Small bool
	// Color fills the count or the dot: the error color when unset.
	Color sty.Color
	// Status colors the status dot shown when the badge has no content; Processing pulses.
	Status BadgeStatus
	// Text shows beside the status dot.
	Text string
}

var badgePulse = 1200 * time.Millisecond

// Badge shows a count or a dot on the top right corner of what content builds, or, without
// content, a status dot beside p.Text.
func Badge(p BadgeProps, content func()) ui.Element {
	tk := theme.SurfaceTokens()
	if content == nil {
		return badgeStatus(tk, p)
	}
	root := ui.Box().Style(sty.AlignSelf(sty.Start), sty.NoShrink(true))
	root.Children(func() {
		content()
		max := p.OverflowCount
		if max <= 0 {
			max = 99
		}
		if !p.Dot && p.Count == 0 && !p.ShowZero {
			return
		}
		bg := p.Color
		if bg == (sty.Color{}) {
			bg = tk.Error
		}

		pill := ui.Row().Style(
			sty.Position(sty.Absolute), sty.Top(0), sty.Right(0), sty.Background(bg),
			sty.Align(sty.Center), sty.Justify(sty.Center), sty.TranslatePercent(50, -50),
		).PassThrough(true)
		if p.Dot {
			pill.Style(sty.Width(8), sty.Height(8), sty.Radius(4))
			return
		}
		h := float32(18)
		if p.Small {
			h = 14
		}
		text := strconv.Itoa(p.Count)
		if p.Count > max {
			text = strconv.Itoa(max) + "+"
		}

		pill.Style(
			sty.Height(h), sty.MinWidth(h), sty.Padding(0, 5), sty.Radius(h/2),
			sty.Shadow(sty.BoxShadow{X: 0, Y: 0, Blur: 0, Spread: 1.5, Color: tk.BgContainer}),
			sty.TextColor(sty.RGB(255, 255, 255)), sty.FontSize(11), sty.FontWeight(500),
			sty.Font("monospace"), sty.FontFeatures("tnum"),
		)
		pill.Children(func() { ui.Text(text).Style(sty.SingleLine(true), sty.LineHeight(1)) })
	})
	return root
}

func badgeStatus(tk *theme.Tokens, p BadgeProps) ui.Element {
	color := p.Color
	if color == (sty.Color{}) {
		color = map[BadgeStatus]sty.Color{
			BadgeDefault: tk.TextQuaternary, BadgeSuccess: tk.Success, BadgeProcessing: tk.Info,
			BadgeError: tk.Error, BadgeWarning: tk.Warning,
		}[p.Status]
	}
	root := ui.Row().Style(sty.Gap(8), sty.Align(sty.Center), sty.AlignSelf(sty.Start))
	root.Children(func() {
		dot := ui.Box().Style(sty.Width(6), sty.Height(6), sty.Radius(3), sty.Background(color), sty.NoShrink(true))
		if p.Status == BadgeProcessing {
			t := ui.Loop(badgePulse, ui.EaseOut)
			dot.Children(func() {
				s := func() float32 { return 1 + 1.4*t.Get() }

				ui.Box().Style(
					sty.Position(sty.Absolute), sty.Left(-1), sty.Top(-1), sty.Radius(4), sty.BorderWidth(1),
					sty.BorderColor(color), sty.Opacity(func() float32 { return 1 - t.Get() }), sty.Width(8),
					sty.Height(8), sty.Scale(s),
				)
			})
		}
		if p.Text != "" {
			ui.Text(p.Text).Style(sty.TextColor(tk.Text))
		}
	})
	return root
}
