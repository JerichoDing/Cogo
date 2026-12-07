package input

import (
	"github.com/JerichoDing/cogo/pkg/field"
	"github.com/JerichoDing/cogo/pkg/lucide"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Basic() {
	query := ui.NewSignal("")
	email := ui.NewSignal("")
	ui.Column().Style(style.Gap(12), style.Width(320)).Children(func() {
		field.Input(query, field.InputProps{Placeholder: "Search", Prefix: lucide.Search()})
		field.Input(email, field.InputProps{Placeholder: "Email", InvalidWhen: func() bool { value := email.Get(); return value != "" && !validEmail(value) }})
	})
}

func validEmail(s string) bool {
	for i := 1; i < len(s)-1; i++ {
		if s[i] == '@' {
			return true
		}
	}
	return false
}
