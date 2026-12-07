package text

import (
	"github.com/JerichoDing/cogo/pkg/display"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Basic() {
	ui.Column().Style(s.Gap(8)).Children(func() {
		display.Text("Cogo (default)", display.TextProps{})
		display.Text("Cogo (secondary)", display.TextProps{Type: display.TextSecondary})
		display.Text("Cogo (success)", display.TextProps{Type: display.TextSuccess})
		display.Text("Cogo (warning)", display.TextProps{Type: display.TextWarning})
		display.Text("Cogo (danger)", display.TextProps{Type: display.TextDanger})
		display.Text("Cogo (disabled)", display.TextProps{Disabled: true})
		ui.Row().Style(s.Gap(16)).Children(func() {
			display.Text("strong", display.TextProps{Strong: true})
			display.Text("italic", display.TextProps{Italic: true})
			display.Text("underline", display.TextProps{Underline: true})
			display.Text("delete", display.TextProps{Delete: true})
			display.Text("code", display.TextProps{Code: true})
			display.Text("mark", display.TextProps{Mark: true})
		})
		display.Text("Thinking…", display.TextProps{Shiny: true})
	})
}
