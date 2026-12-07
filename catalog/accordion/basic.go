package accordion

import (
	"github.com/JerichoDing/cogo/pkg/display"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	faq = []struct{ key, q, a string }{
		{"what", "What is Cogo?", "Cogo is a native Go component library for desktop apps."},
		{"go", "Does it run in Go?", "This port draws every component with mygo, natively and in the browser through WebAssembly."},
		{"theme", "Can I change the theme?", "The components read the Cogo tokens, light and dark, from the theme package."},
	}
)

func Basic() {
	faqOpen := ui.NewSet[string]()
	ui.Column().Style(s.Width(480), s.Height(200)).Children(func() {
		items := make([]display.AccordionItem, len(faq))
		for i, f := range faq {
			items[i] = display.AccordionItem{Key: f.key, Title: f.q}
		}
		display.Accordion(faqOpen, display.AccordionProps{Items: items, Single: true}, func(key string) {
			for _, f := range faq {
				if f.key == key {
					ui.Text(f.a)
				}
			}
		})
	})
}
