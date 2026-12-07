package snippet

import (
	"github.com/JerichoDing/cogo/pkg/code"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Basic() {
	ui.Column().Style(s.Gap(12), s.Align(s.Start)).Children(func() {
		code.Snippet("go get github.com/JerichoDing/cogo", code.SnippetProps{Language: "sh", Prefix: "$"})
		code.Snippet("bun run dev", code.SnippetProps{Language: "sh", Prefix: "$", Variant: code.Outlined})
		code.Snippet("npx wrangler deploy", code.SnippetProps{Language: "sh", Variant: code.Borderless})
	})
}
