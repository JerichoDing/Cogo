package qrcode

import (
	"github.com/JerichoDing/cogo/pkg/code"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Status() {
	root := ui.Row().Style(s.Gap(16))

	expired := ui.NewSignal(true)
	root.Children(func() {
		code.QRCode("https://github.com/JerichoDing/cogo", code.QRCodeProps{Status: code.QRLoading})
		ui.DynamicOn(expired.Get, func(isExpired bool) {
			status := code.QRActive
			if isExpired {
				status = code.QRExpired
			}
			code.QRCode("https://github.com/JerichoDing/cogo/issues", code.QRCodeProps{Status: status,
				OnRefresh: func() { expired.Set(false) }})
		})
	})
}
