package tag

import (
	"github.com/JerichoDing/cogo/pkg/display"
	"github.com/JerichoDing/cogo/pkg/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Sizes() {
	for _, round := range []bool{false, true} {
		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			display.Tag("Small", display.TagProps{Size: theme.Small, Round: round, Color: display.TagGeekblue})
			display.Tag("Middle", display.TagProps{Size: theme.Middle, Round: round, Color: display.TagGeekblue})
			display.Tag("Large", display.TagProps{Size: theme.Large, Round: round, Color: display.TagGeekblue})
		})
	}
}
