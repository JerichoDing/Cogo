package segmented

import (
	"github.com/JerichoDing/cogo/pkg/action"
	"github.com/egoist/mygo/ui"
)

func Basic() {
	period := ui.NewSignal(0)
	action.Segmented(period, []string{"Daily", "Weekly", "Monthly", "Yearly"}, action.SegmentedProps{})
}
