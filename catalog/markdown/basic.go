package markdown

import (
	"github.com/JerichoDing/cogo/pkg/markdown"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const article = "# Cogo\n\n" +
	"Cogo for [mygo](https://github.com/egoist/mygo): **bold**, *italic*, ~~struck~~, `inline code` and a footnote[^1].\n\n" +
	"## Lists\n\n- Signal-driven views\n- Native and WebAssembly\n  - macOS, Windows, Linux\n  - Browsers\n\n" +
	"1. Write the view\n2. Run it\n\n- [x] Highlighter\n- [ ] Mermaid\n\n" +
	"> Quotes keep a bar along their side and the secondary text color.\n\n" +
	"> [!TIP]\n> GitHub's alerts take Cogo's status colors.\n\n" +
	"> [!WARNING]\n> Pickers are niche; common components come first.\n\n" +
	"### Table\n\n| Prop | Type | Default |\n| --- | --- | --- |\n| `Variant` | `Variant` | `Default` |\n| `FontSize` | `float32` | 16 |\n\n" +
	"---\n\n[^1]: Footnotes gather at the end.\n"

func Basic() {
	ui.Column().Style(s.Width(640)).Children(func() {
		markdown.Markdown(article, markdown.MarkdownProps{})
	})
}
