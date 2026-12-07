package highlighter

import (
	"github.com/JerichoDing/cogo/pkg/action"
	"github.com/JerichoDing/cogo/pkg/code"
	"github.com/JerichoDing/cogo/pkg/lucide"
	"github.com/JerichoDing/cogo/pkg/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func FullFeatured() {
	ui.Column().Style(s.Gap(16), s.Width(560)).Children(func() {
		code.Highlighter(goSample, code.HighlighterProps{
			Language: "go", FullFeatured: true, FileName: "greet.go",
			Actions: func() {
				action.ActionIcon(lucide.Play(), action.ActionIconProps{Size: theme.Small, Title: "Run"})
			},
		})
		code.Highlighter(tsSample, code.HighlighterProps{Language: "ts", FullFeatured: true, Wrap: true, DefaultCollapsed: true})
	})
}
