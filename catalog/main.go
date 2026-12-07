package main

import (
	"github.com/JerichoDing/cogo/pkg/action"
	"github.com/JerichoDing/cogo/pkg/theme"
	"log"
	"os"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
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
)

func main() {
	content := index
	if len(os.Args) > 1 && os.Args[1] != "" {
		view, ok := registry.Get(os.Args[1])
		if !ok {
			log.Fatalf("catalog: no demo named %q; have %v", os.Args[1], registry.Names())
		}
		content = func(c *ui.Context) { preview(c, view) }
	}
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{Title: "Cogo", Width: 720, Height: 480, Content: ui.View(content)})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

func preview(c *ui.Context, view func(c *ui.Context)) {
	theme.Apply(c)
	ui.Column(c).Fill().Center().Gap(12).Padding(20).
		Background(theme.TokensOf(c).BgContainer).
		Children(func() { view(c) })
}

var chosen string

func index(c *ui.Context) {
	theme.Apply(c)
	names := registry.Names()
	if chosen == "" && len(names) > 0 {
		chosen = names[0]
	}
	tk := theme.TokensOf(c)
	ui.Row(c).Fill().AlignItems(ui.Stretch).Children(func() {
		ui.Scroll(c).Width(200).Background(tk.BgLayout).Children(func() {
			ui.Column(c).Padding(8).Gap(2).Children(func() {
				for _, name := range names {
					variant := action.Text
					if name == chosen {
						variant = action.Filled
					}
					if action.Button(c.Key(name), name, action.ButtonProps{Variant: variant}).AlignSelf(ui.Stretch).Clicked() {
						chosen = name
					}
				}
			})
		})
		ui.Column(c).Grow(1).Children(func() {
			if view, ok := registry.Get(chosen); ok {
				preview(c, view)
			}
		})
	})
}
