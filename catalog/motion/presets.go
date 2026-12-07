package motion

import (
	"github.com/JerichoDing/cogo/pkg/action"
	"github.com/JerichoDing/cogo/pkg/motion"
	"github.com/JerichoDing/cogo/pkg/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Presets() {
	shown := map[string]*ui.Signal[bool]{}
	tk := theme.SurfaceTokens()
	ui.Row().Style(s.Gap(8), s.Wrap(true), s.Justify(s.Center)).Children(func() {
		for _, name := range []string{"Popup", "Tooltip", "Modal", "Drawer", "Toast", "Collapse"} {
			open := ui.NewSignal(false)
			shown[name] = open
			ui.DynamicOn(open.Get, func(active bool) {
				variant := action.Default
				if active {
					variant = action.Primary
				}
				action.Button(name, action.ButtonProps{Variant: variant, Size: theme.Small}).OnClick(func() { open.Set(!active) })
			})
		}
	})

	stage := ui.Box().Style(s.AlignSelf(s.Stretch), s.Height(260), s.Radius(tk.BorderRadiusLG), s.Background(tk.BgLayout), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Overflow(s.Clip))
	stage.Children(func() {
		ui.Show(shown["Collapse"], func() {
			ui.Column().Key("collapse").Style(s.Position(s.Absolute), s.Top(16), s.Left(16), s.Width(200), s.Padding(12), s.Gap(6), s.Radius(tk.BorderRadius), s.Background(tk.BgContainer), motion.Collapse()).
				Children(func() {
					ui.Text("Collapse").Style(s.FontWeight(600))
					ui.Text("Height grows in while the content rises 6 DIPs.").Style(s.FontSize(tk.FontSizeSM), s.TextColor(tk.TextSecondary))
				})
		})
		ui.Show(shown["Popup"], func() {
			card(tk, "popup", "Popup").Style(s.Position(s.Absolute), s.Top(16), s.Left(420), motion.Popup())
		})
		ui.Show(shown["Tooltip"], func() {
			ui.Text("Tooltip").Key("tooltip").Style(s.Position(s.Absolute), s.Top(110), s.Left(32), s.Padding(4, 8), s.Radius(tk.BorderRadiusSM), s.Background(tk.BgElevated), s.TextColor(tk.Text), s.FontSize(tk.FontSizeSM), motion.Tooltip())
		})
		ui.Show(shown["Toast"], func() {
			card(tk, "toast", "Toast").Style(s.Position(s.Absolute), s.Bottom(16), s.Left(16), motion.Toast(motion.Bottom))
		})
		ui.Show(shown["Modal"], func() {
			ui.Box().Key("backdrop").Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0), s.Background(tk.BgMask), motion.Backdrop())
			card(tk, "modal", "Modal").Style(s.Position(s.Absolute), s.Top(80), s.Left(160), s.Width(220), motion.Modal())
		})
		ui.Show(shown["Drawer"], func() {
			ui.Column().Key("drawer").Style(s.Position(s.Absolute), s.Top(0), s.Right(0), s.Bottom(0), s.Width(180), s.Padding(16), s.Background(tk.BgElevated), s.BorderColor(s.Palette.Border), s.BorderWidth(0, 0, 0, 1)).
				Style(motion.Drawer(motion.Right)).
				Children(func() { ui.Text("Drawer").Style(s.FontWeight(600)) })
		})
	})
}

func card(tk *theme.Tokens, key, title string) ui.Element {
	return ui.Column().Key(key).Style(s.Padding(12), s.Gap(4), s.Radius(tk.BorderRadius), s.Background(tk.BgElevated), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Shadow(s.BoxShadow{X: 0, Y: 6, Blur: 16, Spread: 0, Color: s.RGBA(0, 0, 0, 0.12)})).
		Children(func() {
			ui.Text(title).Style(s.FontWeight(600))
			ui.Text("cogo motion preset").Style(s.FontSize(tk.FontSizeSM), s.TextColor(tk.TextSecondary))
		})
}
