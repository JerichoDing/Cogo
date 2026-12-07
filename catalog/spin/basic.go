package spin

import (
	"github.com/JerichoDing/cogo/pkg/feedback"
	"github.com/JerichoDing/cogo/pkg/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	sizes = []theme.Size{theme.Small, theme.Middle, theme.Large}
)

func Basic() {
	ui.Column().Style(style.Gap(16)).Children(func() {
		ui.Row().Style(style.Gap(16), style.Align(style.Center)).Children(func() {
			for _, s := range sizes {

				feedback.Spin(feedback.SpinProps{Size: s}, nil)
			}
		})
		ui.Row().Style(style.Gap(16), style.Align(style.Center)).Children(func() {
			feedback.Spin(feedback.SpinProps{Percent: ui.NewSignal(float32(30))}, nil)
			feedback.Spin(feedback.SpinProps{Percent: ui.NewSignal(float32(72)), Size: theme.Large}, nil)
		})
		ui.Row().Style(style.Gap(16), style.Align(style.Center)).Children(func() {
			for _, s := range sizes {
				feedback.Spin(feedback.SpinProps{Variant: feedback.SpinNetwork, Size: s}, nil)
			}
		})
	})
}
