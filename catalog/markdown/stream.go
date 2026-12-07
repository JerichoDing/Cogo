package markdown

import (
	"time"

	"github.com/JerichoDing/cogo/pkg/action"
	"github.com/JerichoDing/cogo/pkg/markdown"
	"github.com/JerichoDing/cogo/pkg/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const streamed = "Streaming fits a chat reply: text comes in at an **even pace**, each character fading in, and `half-written syntax` shows as it will most likely end.\n\n" +
	"- Lists grow item by item\n- Links like [Cogo](https://github.com/JerichoDing/cogo) appear once complete\n- Code blocks grow line by line\n\n" +
	"```go\nfunc reply(w io.Writer, words []string) {\n\tfor _, w := range words {\n\t\tfmt.Fprint(w, w, \" \")\n\t}\n}\n```\n\n" +
	"| Preset | Catch-up |\n| --- | --- |\n| Realtime | 40 ms |\n| Balanced | 120 ms |\n| Silky | 170 ms |\n\n" +
	"That is the whole reply."

func Stream() {
	c := ui.Current()
	tk := theme.SurfaceTokens()
	restart := ui.NewSignal(0)
	mode := ui.NewSignal(markdown.Balanced)
	reset := func() { restart.Set(restart.Peek() + 1) }
	ui.Column().Style(s.Width(560), s.Height(600), s.Gap(12)).Children(func() {
		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			action.Button("Restart", action.ButtonProps{Size: theme.Small}).OnClick(reset)
			for i, name := range []string{"Balanced", "Realtime", "Silky"} {
				ui.DynamicOn(mode.Get, func(selected markdown.Smoothing) {
					variant := action.Default
					if selected == markdown.Smoothing(i) {
						variant = action.Primary
					}
					action.Button(name, action.ButtonProps{Size: theme.Small, Variant: variant}).OnClick(func() { mode.Set(markdown.Smoothing(i)); reset() })
				})
			}
		})
		ui.Column().Style(s.Padding(12, 16), s.Radius(tk.BorderRadiusLG), s.Background(tk.FillQuaternary)).Children(func() {
			ui.DynamicOn(restart.Get, func(_ int) {
				src := ui.NewSignal("")
				start := c.Now()
				var cancel func()
				var tick func()
				tick = func() {
					n := min(len(streamed), int(c.Now().Sub(start)/time.Millisecond)/12)
					for n < len(streamed) && streamed[n]&0xC0 == 0x80 {
						n++
					}
					src.Set(streamed[:n])
					if n < len(streamed) {
						cancel = c.After(16*time.Millisecond, tick)
					}
				}
				cancel = c.After(16*time.Millisecond, tick)
				ui.OnCleanup(func() {
					if cancel != nil {
						cancel()
					}
				})
				done := func() bool { return len(src.Get()) == len(streamed) }
				md := markdown.Markdown(src, markdown.MarkdownProps{Variant: markdown.Chat, Animated: true, Done: done, Smoothing: mode.Peek()})
				ui.Show(func() bool { return done() && md.Revealed().Get() }, func() {
					ui.Text("Done").Style(s.FontSize(12), s.TextColor(tk.TextTertiary))
				})
			})
		})
	})
}
