package text

import (
	"strconv"

	"github.com/JerichoDing/cogo/pkg/display"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Headings() {
	ui.Column().Style(s.Gap(4)).Children(func() {
		for h := 1; h <= 5; h++ {
			display.Text("h"+strconv.Itoa(h)+". Cogo", display.TextProps{Heading: h})
		}
	})
}
