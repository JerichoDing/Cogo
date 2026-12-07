package rate

import (
	"fmt"

	"github.com/JerichoDing/cogo/pkg/choice"
	"github.com/JerichoDing/cogo/pkg/lucide"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Basic() {
	stars := ui.NewSignal(3.0)
	hearts := ui.NewSignal(2.0)
	ui.Column().Style(s.Gap(16)).Children(func() {
		choice.Rate(stars, choice.RateProps{}).Label("Rating")
		choice.Rate(hearts, choice.RateProps{Character: lucide.Heart(), Color: s.Hex("#f5222d"), Size: 24}).Label("Love")
		fixed := ui.NewSignal(4.0)
		choice.Rate(fixed, choice.RateProps{Disabled: true}).Label("Read only")
		ui.Text(func() string { return fmt.Sprintf("%g stars · %g hearts", stars.Get(), hearts.Get()) }).Style(s.FontSize(12))
	})
}
