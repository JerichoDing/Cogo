package guidecard

import (
	"github.com/JerichoDing/cogo/pkg/layout"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Basic() {
	ui.Row().Style(s.Gap(16), s.Align(s.Start)).Children(func() {
		for _, v := range []layout.BlockVariant{layout.BlockFilled, layout.BlockOutlined, layout.BlockBorderless} {

			layout.GuideCard(layout.GuideCardProps{Variant: v, Shadow: v == layout.BlockOutlined,
				Title: "Meet your agents", Desc: "Agents remember your context and pick up where you left off."}).Style(s.Width(220))
		}
	})
}
