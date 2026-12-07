package highlighter

import (
	"github.com/JerichoDing/cogo/pkg/code"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Basic() {
	ui.Column().Style(s.Gap(16), s.Width(560)).Children(func() {
		code.Highlighter(goSample, code.HighlighterProps{Language: "go"})
		code.Highlighter(tsSample, code.HighlighterProps{Language: "ts"})
	})
}
