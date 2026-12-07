package radio

import (
	"github.com/JerichoDing/cogo/pkg/choice"
	"github.com/egoist/mygo/ui"
)

func Vertical() {
	density := ui.NewSignal(1)

	choice.RadioGroup(choice.RadioGroupProps{Vertical: true}, func() {
		for i, label := range []string{"Compact", "Comfortable", "Spacious"} {
			choice.Radio(density, i, label, choice.RadioProps{Size: 20})
		}
	}).Label("Density")
}
