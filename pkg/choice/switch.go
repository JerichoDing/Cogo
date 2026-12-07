package choice

import (
	"time"

	"github.com/JerichoDing/cogo/pkg/motion"
	"github.com/JerichoDing/cogo/pkg/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type SwitchProps struct {
	// Size is theme.Middle (36 by 22 DIPs) or theme.Small (28 by 16).
	Size theme.Size
}

type switchMetrics struct {
	w, h, thumb, checkedX, pressedCheckedX, pressedWidth float32
}

var switchTransition = ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: motion.EaseOut}, Colors: true, Shadow: true})

func Switch(on *ui.Signal[bool], p SwitchProps) ui.Element {
	palette := ui.NewMemo(theme.TokensOf)
	m := switchMetrics{36, 22, 18, 14, 10, 22}
	if p.Size == theme.Small {
		m = switchMetrics{28, 16, 12, 12, 8, 16}
	}

	track := ui.SwitchBase(on).Style(s.Width(m.w), s.Height(m.h), s.Padding(2), s.Radius(100), s.Cursor(s.CursorPointer), switchTransition, s.Dynamic(func() s.Attr {
		tk := palette.Get()
		if on.Get() {
			return s.Of(s.Background(tk.Primary), s.Hover(s.Background(tk.PrimaryHover)), s.Shadow(s.BoxShadow{Inset: true, Y: 1.5, Blur: 3, Color: s.RGBA(0, 0, 0, .18)}))
		}
		return s.Of(s.Background(tk.FillSecondary), s.Hover(s.Background(tk.Fill)), s.Shadow(s.BoxShadow{Inset: true, Y: 1.5, Blur: 2, Color: s.RGBA(0, 0, 0, .08)}))
	}))
	pressed := ui.NewSignal(false)
	track.OnPress(pressed.Set)
	track.Children(func() {
		ui.Box().Style(s.Height(m.thumb), s.Radius(m.thumb/2), s.Background(func() s.Color { return palette.Get().BgContainer }), s.Shadow(s.BoxShadow{Spread: .5, Color: s.RGBA(0, 0, 0, .04)}, s.BoxShadow{Y: 1, Blur: 1, Color: s.RGBA(0, 0, 0, .06)}, s.BoxShadow{Y: 3, Blur: 8, Color: s.RGBA(0, 30, 80, .16)}), ui.Animate(&ui.Transition{Animation: motion.SwitchThumb, Width: true, Pose: true}), s.Dynamic(func() s.Attr {
			x, w := float32(0), m.thumb
			if pressed.Get() {
				w = m.pressedWidth
			}
			if on.Get() {
				x = m.checkedX
				if pressed.Get() {
					x = m.pressedCheckedX
				}
			}
			return s.Of(s.Width(w), s.Translate(x, 0))
		}))
	})
	return track
}
