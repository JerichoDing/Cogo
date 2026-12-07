package editabletext

import (
	"github.com/JerichoDing/cogo/pkg/field"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Basic() {
	title := ui.NewSignal("Weekly planning")
	editing := ui.NewSignal(false)
	ui.Column().Style(s.Width(360)).Children(func() {
		field.EditableText(title, editing, field.EditableTextProps{})
	})
}
