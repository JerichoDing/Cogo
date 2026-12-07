package scrollarea

import (
	"github.com/JerichoDing/cogo/pkg/display"
	"github.com/JerichoDing/cogo/pkg/layout"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var topics = []string{"Design", "Engineering", "Research", "Marketing", "Sales", "Support", "Finance", "Legal", "Operations", "People", "Data", "Security"}

func Horizontal() {
	layout.ScrollArea(layout.ScrollAreaProps{Direction: layout.Horizontal, Fade: true}, func() {
		ui.Row().Style(s.Gap(8), s.Padding(4, 4, 16, 4)).Children(func() {
			for _, topic := range topics {

				display.Tag(topic, display.TagProps{})
			}
		})
	}).Style(s.Width(360), s.Height(48))
}
