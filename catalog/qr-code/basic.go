package qrcode

import (
	"github.com/JerichoDing/cogo/pkg/code"
	"github.com/JerichoDing/cogo/pkg/display"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Basic() {
	ui.Row().Style(s.Gap(16), s.Align(s.Center)).Children(func() {
		code.QRCode("https://github.com/JerichoDing/cogo", code.QRCodeProps{})
		code.QRCode("https://github.com/JerichoDing/cogo", code.QRCodeProps{Icon: func() {
			display.Avatar("🤯", display.AvatarProps{Size: 36, Background: s.Hex("#ffffff")})
		}})
		code.QRCode("https://github.com/JerichoDing/cogo", code.QRCodeProps{Size: 120,
			Color: s.Hex("#5b3cc4"), Background: s.Hex("#f4f0ff"), NoBorder: true})
	})
}
