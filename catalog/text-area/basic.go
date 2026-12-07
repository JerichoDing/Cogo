package textarea

import (
	"github.com/JerichoDing/cogo/pkg/field"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Basic() {
	notes := ui.NewSignal("")
	feedback := ui.NewSignal("")
	ui.Column().Style(s.Gap(12), s.Width(360)).Children(func() {
		field.TextArea(notes, field.TextAreaProps{Placeholder: "Grows from 2 to 6 lines", MaxRows: 6})
		field.TextArea(feedback, field.TextAreaProps{Placeholder: "Filled", Variant: field.InputFilled})
	})
}
