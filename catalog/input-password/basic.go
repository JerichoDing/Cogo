package inputpassword

import (
	"github.com/JerichoDing/cogo/pkg/field"
	"github.com/JerichoDing/cogo/pkg/lucide"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Basic() {
	key := ui.NewSignal("sk-cogo-1234567890")
	ui.Column().Style(s.Gap(12), s.Width(320)).Children(func() {
		field.InputPassword(key, field.InputProps{Prefix: lucide.KeyRound(), Placeholder: "API key"}).Label("API key")
	})
}
