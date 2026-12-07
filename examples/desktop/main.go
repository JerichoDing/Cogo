package main

import (
	"log"

	"github.com/JerichoDing/cogo/examples/desktop/locales"
	"github.com/JerichoDing/cogo/pkg/feedback"
	"github.com/JerichoDing/cogo/pkg/theme"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var state = newApp()

var setAppLocale = func(tag string) { mygo.App.SetLocale(tag) }

type titleBarState struct {
	revision uint64
	metrics  ui.TitleBar
	sidebar  bool
}

func root() {
	theme.Apply()
	c := ui.Current()
	ui.DynamicOn(c.Locale, func(string) { workspaceView() })
}

func workspaceView() {
	c := ui.Current()
	tk := theme.SurfaceTokens()
	vibrancy := c.Vibrancy()
	page := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(func() s.Color {
		if vibrancy.Get() {
			return s.Transparent
		}
		return tk.BgLayout
	}))
	page.Children(func() {
		ui.DynamicOn(func() titleBarState {
			return titleBarState{state.navigation.Get(), c.TitleBar().Get(), state.sidebarOpen.Get()}
		}, titleBar)
		ui.Row().Style(s.Grow(1), s.Basis(0), s.MinHeight(0), s.Align(s.Stretch)).Children(func() {
			ui.DynamicOn(state.navigation.Get, func(uint64) { sidebar() })
			ui.DynamicOn(func() string { state.navigation.Get(); return state.current() }, func(string) { contentCard() })
		})
		feedback.ToastHost(feedback.ToastHostProps{})
	})
}

func windowOptions() mygo.WindowOptions {
	return mygo.WindowOptions{
		Title:                locales.AppName(),
		Width:                1280,
		Height:               820,
		MinWidth:             960,
		MinHeight:            600,
		TitleBarStyle:        mygo.TitleBarHidden,
		TrafficLightPosition: &mygo.Point{X: 12, Y: 12},
		Vibrancy:             mygo.VibrancySidebar,
		BackgroundColor:      "light-dark(#f7f7f5, #202020)",
		Content:              ui.View(root),
	}
}

func main() {
	mygo.App.WhenReady(func() { mygo.NewWindow(windowOptions()) })
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
