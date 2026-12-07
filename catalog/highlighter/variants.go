package highlighter

import (
	"github.com/JerichoDing/cogo/pkg/code"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Variants() {
	ui.Column().Style(s.Gap(16), s.Width(560)).Children(func() {
		for _, v := range []code.Variant{code.Filled, code.Outlined, code.Borderless} {
			code.Highlighter(`const answer = 42; // the answer`, code.HighlighterProps{Language: "js", Variant: v})
		}
		code.Highlighter(`const answer = 42; // with a shadow`, code.HighlighterProps{Language: "js", Variant: code.Outlined, Shadow: true})
	})
}
