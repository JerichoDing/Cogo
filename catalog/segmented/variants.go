package segmented

import (
	"github.com/JerichoDing/cogo/pkg/action"
	"github.com/JerichoDing/cogo/pkg/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Variants() {
	options := []string{"List", "Board", "Calendar"}
	ui.Column().Style(s.Gap(12), s.Width(360), s.Align(s.Center)).Children(func() {
		action.Segmented(ui.NewSignal(0), options, action.SegmentedProps{Variant: action.SegmentedOutlined})
		action.Segmented(ui.NewSignal(0), options, action.SegmentedProps{Size: theme.Small})
		action.Segmented(ui.NewSignal(0), options, action.SegmentedProps{Size: theme.Large})
		action.Segmented(ui.NewSignal(0), options, action.SegmentedProps{Block: true})
	})
}
