package markdown

import (
	"github.com/JerichoDing/cogo/pkg/markdown"
	"github.com/JerichoDing/cogo/pkg/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const reply = "### Sure, here is how\n\nInstall the package, then import it:\n\n" +
	"```sh\ngo get github.com/JerichoDing/cogo\n```\n\n" +
	"```go\nimport \"github.com/JerichoDing/cogo/pkg/markdown\"\n\nmarkdown.Markdown(reply, markdown.MarkdownProps{Variant: markdown.Chat})\n```\n\n" +
	"The **chat** variant uses 14 DIP text, headings barely larger than it, and tighter room between blocks.\n"

func Chat() {
	tk := theme.SurfaceTokens()

	ui.Column().Style(s.Width(520), s.Padding(12, 16), s.Radius(tk.BorderRadiusLG), s.Background(tk.FillQuaternary)).Children(func() {
		markdown.Markdown(reply, markdown.MarkdownProps{Variant: markdown.Chat})
	})
}
