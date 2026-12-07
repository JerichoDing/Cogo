package agentavatar

import (
	"github.com/JerichoDing/cogo/pkg/display"
	"github.com/JerichoDing/cogo/pkg/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func States() {
	tk := theme.SurfaceTokens()
	ui.Row().Style(s.Gap(24)).Children(func() {
		for i, name := range []string{"Idle", "Working", "Waiting", "Blocked", "Thinking", "Done"} {
			ui.Column().Key(i).Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				display.AgentAvatar(display.AgentAvatarProps{Seed: "CogoChat", Shape: display.AgentFace,
					State: display.AgentState(i), Size: 64, Animated: true})

				ui.Text(name).Style(s.FontSize(12), s.TextColor(tk.TextSecondary))
			})
		}
	})
}
