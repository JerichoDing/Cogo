package segmented

import (
	"github.com/egoist/mygo/ui"
	"github.com/JerichoDing/cogo/pkg/action"
)

var period int

func Basic(c *ui.Context) {
	action.Segmented(c, &period, []string{"Daily", "Weekly", "Monthly", "Yearly"}, action.SegmentedProps{})
}
