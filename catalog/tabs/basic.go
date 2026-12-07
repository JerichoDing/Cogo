package tabs

import (
	"github.com/JerichoDing/cogo/pkg/lucide"
	"github.com/JerichoDing/cogo/pkg/nav"
	"github.com/JerichoDing/cogo/pkg/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	items = []nav.TabItem{
		{Label: "Chat", Icon: lucide.MessageSquare()},
		{Label: "Files", Icon: lucide.Folder()},
		{Label: "Settings", Icon: lucide.Settings()},
		{Label: "Billing", Icon: lucide.CreditCard(), Disabled: true},
	}
	panels = []string{
		"Talk to your agents and keep every conversation in one place.",
		"Upload documents for the agents to read and cite.",
		"Pick the model, the language and how replies are shown.",
		"",
	}
)

func Basic() {
	tk := theme.SurfaceTokens()
	ui.Column().Style(s.Width(420)).Children(func() {
		nav.Tabs(ui.NewSignal(0), nav.TabsProps{Items: items}, func(i int) {

			ui.Text(panels[i]).Style(s.TextColor(tk.TextSecondary))
		})
	})
}
