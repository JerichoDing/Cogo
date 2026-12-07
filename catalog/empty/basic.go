package empty

import (
	"github.com/JerichoDing/cogo/pkg/action"
	"github.com/JerichoDing/cogo/pkg/display"
	"github.com/JerichoDing/cogo/pkg/lucide"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Basic() {
	ui.Column().Style(s.Width(480)).Children(func() {
		display.Empty(display.EmptyProps{
			Icon:        lucide.Inbox(),
			Title:       "No messages yet",
			Description: "Start a conversation and the messages show here.",
			Action:      func() { action.Button("New chat", action.ButtonProps{Variant: action.Primary}) },
		})
	})
}
