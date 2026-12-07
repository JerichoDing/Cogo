package inputpassword

import (
	"github.com/egoist/mygo/ui"
	"github.com/JerichoDing/cogo/pkg/field"
	"github.com/JerichoDing/cogo/pkg/lucide"
)

var key = "sk-cogo-1234567890"

func Basic(c *ui.Context) {
	ui.Column(c).Gap(12).Width(320).Children(func() {
		field.InputPassword(c, &key, field.InputProps{Prefix: lucide.KeyRound(), Placeholder: "API key"}).Label("API key")
	})
}
