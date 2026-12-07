package badge

import (
	"github.com/JerichoDing/cogo/pkg/display"
	"github.com/JerichoDing/cogo/pkg/feedback"
	"github.com/JerichoDing/cogo/pkg/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Basic() {
	tk := theme.SurfaceTokens()
	ui.Row().Style(s.Gap(32), s.Align(s.Center)).Children(func() {
		square := func() {

			ui.Box().Style(s.Width(40), s.Height(40), s.Radius(8), s.Background(tk.FillSecondary))
		}
		feedback.Badge(feedback.BadgeProps{Count: 5}, square)

		feedback.Badge(feedback.BadgeProps{Count: 120}, square)
		feedback.Badge(feedback.BadgeProps{Dot: true}, square)
		feedback.Badge(feedback.BadgeProps{Count: 3, Small: true, Color: tk.Success}, square)
		feedback.Badge(feedback.BadgeProps{Count: 12}, func() { display.Avatar("Ada", display.AvatarProps{Shape: display.AvatarCircle, Size: 40}) })
	})
}
