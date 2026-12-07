package inputotp

import (
	"github.com/JerichoDing/cogo/pkg/field"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Basic() {
	code := ui.NewSignal("")
	invite := ui.NewSignal("")
	verified := ui.NewSignal("Enter the 6-digit code")
	ui.Column().Style(style.Gap(16)).Children(func() {
		field.InputOTP(code, field.InputOTPProps{OnComplete: func(s string) { verified.Set("Verified " + s) }}).Label("Code")
		ui.Text(verified).Style(style.FontSize(12))
		field.InputOTP(invite, field.InputOTPProps{Length: 4, Alphanumeric: true, Variant: field.InputFilled}).Label("Invite")
	})
}
