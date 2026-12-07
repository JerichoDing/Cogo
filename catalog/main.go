package main

import (
	"log"
	"os"

	_ "github.com/JerichoDing/cogo/catalog/accordion"
	_ "github.com/JerichoDing/cogo/catalog/action-icon"
	_ "github.com/JerichoDing/cogo/catalog/action-icon-group"
	_ "github.com/JerichoDing/cogo/catalog/agent-avatar"
	_ "github.com/JerichoDing/cogo/catalog/alert"
	_ "github.com/JerichoDing/cogo/catalog/auto-complete"
	_ "github.com/JerichoDing/cogo/catalog/avatar"
	_ "github.com/JerichoDing/cogo/catalog/badge"
	_ "github.com/JerichoDing/cogo/catalog/block"
	_ "github.com/JerichoDing/cogo/catalog/breadcrumb"
	_ "github.com/JerichoDing/cogo/catalog/burger"
	_ "github.com/JerichoDing/cogo/catalog/button"
	_ "github.com/JerichoDing/cogo/catalog/checkbox"
	_ "github.com/JerichoDing/cogo/catalog/color-picker"
	_ "github.com/JerichoDing/cogo/catalog/color-swatches"
	_ "github.com/JerichoDing/cogo/catalog/context-menu"
	_ "github.com/JerichoDing/cogo/catalog/copy-button"
	_ "github.com/JerichoDing/cogo/catalog/date-picker"
	_ "github.com/JerichoDing/cogo/catalog/divider"
	_ "github.com/JerichoDing/cogo/catalog/draggable-panel"
	_ "github.com/JerichoDing/cogo/catalog/draggable-side-nav"
	_ "github.com/JerichoDing/cogo/catalog/drawer"
	_ "github.com/JerichoDing/cogo/catalog/dropdown-menu"
	_ "github.com/JerichoDing/cogo/catalog/editable-text"
	_ "github.com/JerichoDing/cogo/catalog/empty"
	_ "github.com/JerichoDing/cogo/catalog/floating-panel"
	_ "github.com/JerichoDing/cogo/catalog/floating-sheet"
	_ "github.com/JerichoDing/cogo/catalog/form"
	_ "github.com/JerichoDing/cogo/catalog/grid"
	_ "github.com/JerichoDing/cogo/catalog/group-avatar"
	_ "github.com/JerichoDing/cogo/catalog/guide-card"
	_ "github.com/JerichoDing/cogo/catalog/header"
	_ "github.com/JerichoDing/cogo/catalog/highlighter"
	_ "github.com/JerichoDing/cogo/catalog/home"
	_ "github.com/JerichoDing/cogo/catalog/hotkey"
	_ "github.com/JerichoDing/cogo/catalog/hotkey-input"
	_ "github.com/JerichoDing/cogo/catalog/icon"
	_ "github.com/JerichoDing/cogo/catalog/image"
	_ "github.com/JerichoDing/cogo/catalog/image-select"
	_ "github.com/JerichoDing/cogo/catalog/input"
	_ "github.com/JerichoDing/cogo/catalog/input-number"
	_ "github.com/JerichoDing/cogo/catalog/input-otp"
	_ "github.com/JerichoDing/cogo/catalog/input-password"
	_ "github.com/JerichoDing/cogo/catalog/layout"
	_ "github.com/JerichoDing/cogo/catalog/list"
	_ "github.com/JerichoDing/cogo/catalog/markdown"
	_ "github.com/JerichoDing/cogo/catalog/modal"
	_ "github.com/JerichoDing/cogo/catalog/motion"
	_ "github.com/JerichoDing/cogo/catalog/pagination"
	_ "github.com/JerichoDing/cogo/catalog/popover"
	_ "github.com/JerichoDing/cogo/catalog/progress"
	_ "github.com/JerichoDing/cogo/catalog/qr-code"
	_ "github.com/JerichoDing/cogo/catalog/radio"
	_ "github.com/JerichoDing/cogo/catalog/rate"
	"github.com/JerichoDing/cogo/catalog/registry"
	_ "github.com/JerichoDing/cogo/catalog/result"
	_ "github.com/JerichoDing/cogo/catalog/scroll-area"
	_ "github.com/JerichoDing/cogo/catalog/search-bar"
	_ "github.com/JerichoDing/cogo/catalog/segmented"
	_ "github.com/JerichoDing/cogo/catalog/select"
	_ "github.com/JerichoDing/cogo/catalog/side-nav"
	_ "github.com/JerichoDing/cogo/catalog/skeleton"
	_ "github.com/JerichoDing/cogo/catalog/slider"
	_ "github.com/JerichoDing/cogo/catalog/snippet"
	_ "github.com/JerichoDing/cogo/catalog/sortable-list"
	_ "github.com/JerichoDing/cogo/catalog/spin"
	_ "github.com/JerichoDing/cogo/catalog/steps"
	_ "github.com/JerichoDing/cogo/catalog/switch"
	_ "github.com/JerichoDing/cogo/catalog/tabs"
	_ "github.com/JerichoDing/cogo/catalog/tag"
	_ "github.com/JerichoDing/cogo/catalog/text"
	_ "github.com/JerichoDing/cogo/catalog/text-area"
	_ "github.com/JerichoDing/cogo/catalog/toast"
	_ "github.com/JerichoDing/cogo/catalog/toggle-group"
	_ "github.com/JerichoDing/cogo/catalog/tokens"
	_ "github.com/JerichoDing/cogo/catalog/tooltip"
	_ "github.com/JerichoDing/cogo/catalog/upload"
	"github.com/JerichoDing/cogo/pkg/action"
	"github.com/JerichoDing/cogo/pkg/theme"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func main() {
	content := index
	if len(os.Args) > 1 && os.Args[1] != "" {
		view, ok := registry.Get(os.Args[1])
		if !ok {
			log.Fatalf("catalog: no demo named %q; have %v", os.Args[1], registry.Names())
		}
		content = func() { preview(view) }
	}
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{Title: "Cogo", Width: 720, Height: 480, Content: ui.View(content)})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

func preview(view func()) {
	theme.Apply()
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(12), s.Padding(20), s.Background(func() s.Color { return theme.TokensOf().BgContainer })).Children(view)
}

func index() {
	theme.Apply()
	names := registry.Names()
	if len(names) == 0 {
		return
	}
	chosen := ui.NewSignal(names[0])
	ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Stretch)).Children(func() {
		ui.ScrollView().Style(s.Width(200), s.Background(s.Palette.Background)).Children(func() {
			ui.Column().Style(s.Padding(8), s.Gap(2)).Children(func() {
				for _, name := range names {
					action.Button(name, action.ButtonProps{Variant: action.Text}).Style(s.AlignSelf(s.Stretch), s.Checked(s.Background(s.Palette.SurfacePressed), s.TextColor(s.Palette.Text))).Selected(func() bool { return chosen.Get() == name }).OnClick(func() { chosen.Set(name) })
				}
			})
		})
		ui.Column().Style(s.Grow(1)).Children(func() {
			ui.DynamicOn(chosen.Get, func(name string) {
				if view, ok := registry.Get(name); ok {
					preview(view)
				}
			})
		})
	})
}
