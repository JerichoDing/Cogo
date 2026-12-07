package input

import (
	"github.com/JerichoDing/cogo/pkg/field"
	"github.com/JerichoDing/cogo/pkg/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Sizes() {
	ui.Column().Style(s.Gap(12), s.Width(320)).Children(func() {
		field.Input(ui.NewSignal(""), field.InputProps{Placeholder: "Small", Size: theme.Small})
		field.Input(ui.NewSignal(""), field.InputProps{Placeholder: "Middle"})
		field.Input(ui.NewSignal(""), field.InputProps{Placeholder: "Large", Size: theme.Large})
	})
}
