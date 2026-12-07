package list

import (
	"github.com/JerichoDing/cogo/pkg/action"
	"github.com/JerichoDing/cogo/pkg/display"
	"github.com/JerichoDing/cogo/pkg/lucide"
	"github.com/JerichoDing/cogo/pkg/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Basic() {
	active := ui.NewSignal("translator")
	actions := func() {
		action.ActionIcon(lucide.Pin(), action.ActionIconProps{Size: theme.Small, Title: "Pin"})
		action.ActionIcon(lucide.Ellipsis(), action.ActionIconProps{Size: theme.Small, Title: "More"})
	}
	avatar := func(text string) func() {
		return func() { display.Avatar(text, display.AvatarProps{Size: 32, Shape: display.AvatarCircle}) }
	}
	ui.Column().Style(s.Width(320)).Children(func() {
		display.List(display.ListProps{ActiveKey: active.Get, OnSelect: active.Set, Items: []display.ListItem{
			{Key: "translator", Label: "Translator", Description: "Translate anything into 40 languages", Avatar: avatar("Translator"), Actions: actions},
			{Key: "writer", Label: "Writer", Description: "Drafts, edits and polishes", Avatar: avatar("Writer"), Actions: actions},
			{Key: "coder", Label: "Coder", Description: "Reads and writes code with you", Avatar: avatar("Coder"), Actions: actions},
		}})
	})
}
