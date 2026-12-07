package empty

import (
	"github.com/JerichoDing/cogo/pkg/action"
	"github.com/JerichoDing/cogo/pkg/display"
	"github.com/JerichoDing/cogo/pkg/lucide"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Page() {
	ui.Column().Style(s.Width(560)).Children(func() {
		display.Empty(display.EmptyProps{
			Page:        true,
			Icon:        lucide.FolderOpen(),
			Title:       "This folder is empty",
			Description: "Upload files or create a document to get started. Files you add are shared with everyone in the workspace.",
			Action: func() {
				action.Button("Upload", action.ButtonProps{Variant: action.Primary})
				action.Button("New document", action.ButtonProps{})
			},
		})
	})
}
