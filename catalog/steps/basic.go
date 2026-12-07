package steps

import (
	"github.com/JerichoDing/cogo/pkg/action"
	"github.com/JerichoDing/cogo/pkg/nav"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var setup = []nav.StepItem{
	{Title: "Account", Description: "Sign in"},
	{Title: "Profile", Description: "Name and avatar"},
	{Title: "Workspace", Description: "Invite your team"},
	{Title: "Done"},
}

func Basic() {
	current := ui.NewSignal(1)

	ui.Column().Style(s.Gap(20), s.Width(560)).Children(func() {

		ui.DynamicOn(current.Get, func(index int) {
			nav.Steps(nav.StepsProps{Items: setup, Current: index})
			nav.Steps(nav.StepsProps{Items: setup, Current: index, Dot: true})
		})
		ui.Row().Style(s.Gap(8), s.Justify(s.Center)).Children(func() {
			action.Button("Back", action.ButtonProps{}).OnClick(func() { current.Set(max(0, current.Peek()-1)) })
			action.Button("Next", action.ButtonProps{Variant: action.Primary}).OnClick(func() { current.Set(min(len(setup), current.Peek()+1)) })
		})
	})
}
