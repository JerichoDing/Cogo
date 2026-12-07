package rate

import (
	"fmt"

	"github.com/JerichoDing/cogo/pkg/choice"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Half() {
	half := ui.NewSignal(2.5)
	ui.Column().Style(s.Gap(12)).Children(func() {
		choice.Rate(half, choice.RateProps{AllowHalf: true, Size: 28}).Label("Half stars")
		ui.Text(func() string { return fmt.Sprintf("%g out of 5", half.Get()) }).Style(s.FontSize(12))
	})
}
