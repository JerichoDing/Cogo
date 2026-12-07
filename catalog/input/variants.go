package input

import (
	"github.com/JerichoDing/cogo/pkg/field"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Variants() {
	ui.Column().Style(s.Gap(12), s.Width(320)).Children(func() {
		field.Input(ui.NewSignal(""), field.InputProps{Placeholder: "Outlined"})
		field.Input(ui.NewSignal(""), field.InputProps{Placeholder: "Filled", Variant: field.InputFilled})
		field.Input(ui.NewSignal(""), field.InputProps{Placeholder: "Borderless", Variant: field.InputBorderless})
	})
}
