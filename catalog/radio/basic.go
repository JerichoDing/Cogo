package radio

import (
	"github.com/JerichoDing/cogo/pkg/choice"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Basic() {
	plan := ui.NewSignal("pro")
	ui.Column().Style(s.Gap(16)).Children(func() {
		choice.RadioGroup(choice.RadioGroupProps{}, func() {
			choice.Radio(plan, "free", "Free", choice.RadioProps{})
			choice.Radio(plan, "pro", "Pro", choice.RadioProps{})
			choice.Radio(plan, "team", "Team", choice.RadioProps{})
			choice.Radio(plan, "enterprise", "Enterprise", choice.RadioProps{Disabled: true})
		}).Label("Plan")
		ui.Text(func() string { return "Plan: " + plan.Get() }).Style(s.FontSize(12))
	})
}
