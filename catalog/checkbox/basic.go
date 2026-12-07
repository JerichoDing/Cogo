package checkbox

import (
	"github.com/JerichoDing/cogo/pkg/choice"
	"github.com/egoist/mygo/ui"
)

func Basic() {
	agreed := ui.NewSignal(false)
	choice.Checkbox(agreed, "I agree to the terms", choice.CheckboxProps{})
}
