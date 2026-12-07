package slider

import (
	"fmt"

	"github.com/JerichoDing/cogo/pkg/choice"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Basic() {
	temperature := ui.NewSignal(0.7)
	maxTokens := ui.NewSignal(4096.0)
	locked := ui.NewSignal(30.0)
	ui.Column().Style(s.Gap(20), s.Width(360)).Children(func() {
		row := func(label string, value func() string, slider func()) {
			ui.Column().Key(label).Style(s.Gap(6)).Children(func() {
				ui.Row().Style(s.Justify(s.SpaceBetween), s.FontSize(12)).Children(func() {
					ui.Text(label)
					ui.Text(value)
				})
				slider()
			})
		}
		row("Temperature", func() string { return fmt.Sprintf("%.1f", temperature.Get()) }, func() {
			choice.Slider(temperature, choice.SliderProps{Max: 2, Step: 0.1}).Label("Temperature")
		})
		row("Max tokens", func() string { return fmt.Sprintf("%.0f", maxTokens.Get()) }, func() {
			choice.Slider(maxTokens, choice.SliderProps{Min: 256, Max: 8192, Step: 256}).Label("Max tokens")
		})
		row("Disabled", func() string { return fmt.Sprintf("%.0f", locked.Get()) }, func() {
			choice.Slider(locked, choice.SliderProps{Disabled: true}).Label("Disabled")
		})
	})
}
