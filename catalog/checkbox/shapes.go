package checkbox

import (
	"github.com/JerichoDing/cogo/pkg/choice"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Shapes() {
	ui.Row().Style(s.Gap(20)).Children(func() {
		choice.Checkbox(ui.NewSignal(true), "Square", choice.CheckboxProps{})
		choice.Checkbox(ui.NewSignal(true), "Circle", choice.CheckboxProps{Shape: choice.CheckboxCircle})
		choice.Checkbox(ui.NewSignal(false), "Large", choice.CheckboxProps{Size: 20})
		choice.Checkbox(ui.NewSignal(true), "Disabled", choice.CheckboxProps{}).Disabled(true)
	})
}
