package main

import (
	"strconv"

	"github.com/JerichoDing/cogo/pkg/action"
	"github.com/JerichoDing/cogo/pkg/lucide"
	"github.com/JerichoDing/cogo/pkg/overlay"
	"github.com/JerichoDing/cogo/pkg/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	titleBarHeight  = 38
	titleBarPadding = 12
	trafficLightEnd = 80
	navGroupMinimum = 116
)

func small(title string) action.ActionIconProps {
	return action.ActionIconProps{Size: theme.Small, Title: title}
}

func titleBar(stateOfBar titleBarState) {
	tk := theme.SurfaceTokens()
	bar := stateOfBar.metrics
	height := float32(titleBarHeight)
	if bar.Height > 0 {
		height = bar.Height
	}
	inset := float32(0)
	if bar.Left > 0 {
		inset = max(bar.Left+8, trafficLightEnd) - titleBarPadding
	}
	ui.Row().Style(s.Height(height), s.NoShrink(true), s.Align(s.Center), s.Padding(0, bar.Right+titleBarPadding, 0, titleBarPadding)).DragWindow().Children(func() {
		nav := ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8), s.Padding(0, 8, 0, inset))
		if stateOfBar.sidebar {
			nav.Style(s.Width(func() float32 { return max(state.sidebarWidth.Get()-titleBarPadding, navGroupMinimum+inset) }))
		} else {
			nav.Style(s.Width(navGroupMinimum + inset))
		}
		nav.Children(func() { titleBarNav(stateOfBar.sidebar) })
		tabStrip(tk)
		ui.Row().Style(s.NoShrink(true), s.Gap(8), s.Align(s.Center)).Children(func() {
			action.ActionIcon(lucide.HardDrive(), small(tr().TitleBarDevice()))
			action.ActionIcon(lucide.Wifi(), small(tr().TitleBarOnline()))
		})
	})
}

func titleBarNav(sidebarOpen bool) {
	icon := lucide.PanelLeftClose()
	if !sidebarOpen {
		icon = lucide.PanelLeftOpen()
	}
	action.ActionIcon(icon, small(tr().TitleBarToggleSidebar())).OnClick(func() {
		state.sidebarOpen.Set(!state.sidebarOpen.Get())
	})
	ui.Row().Style(s.Gap(2), s.Align(s.Center)).Children(func() {
		action.ActionIcon(lucide.ArrowLeft(), small(tr().TitleBarBack())).Disabled(!state.canBack()).OnClick(func() {
			state.back()
		})
		action.ActionIcon(lucide.ArrowRight(), small(tr().TitleBarForward())).Disabled(!state.canForward()).OnClick(func() {
			state.forward()
		})
		historyMenu()
	})
}

func historyMenu() {
	open := state.historyOpen
	t := state.tab()
	items := make([]overlay.MenuItem, 0, len(t.history))
	for i := len(t.history) - 1; i >= 0; i-- {
		r := routeOf(t.history[i])
		items = append(items, overlay.MenuItem{Key: strconv.Itoa(i), Label: r.label(), Icon: r.icon(), Disabled: i == t.at})
	}
	overlay.DropdownMenu(open, overlay.DropdownMenuProps{Items: items, OnSelect: func(key string) {
		if i, err := strconv.Atoi(key); err == nil {
			state.goTo(i)
		}
	}}, func(b ui.Element) {
		action.StyleActionIcon(b, lucide.Clock(), action.ActionIconProps{Size: theme.Small, Title: tr().TitleBarHistory(), Active: open.Peek()})
	})
}

func tabStrip(tk *theme.Tokens) {
	ui.Row().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(2), s.Align(s.Center)).Children(func() {
		for i, t := range state.tabs {
			tabItem(tk, routeOf(t.route()), i == state.active, len(state.tabs) > 1, func() { state.activate(i) }, func() { state.closeTab(i) })
		}
		action.ActionIcon(lucide.Plus(), small(tr().TitleBarNewTab())).Style(s.Width(26), s.Height(22), s.Radius(tk.BorderRadiusSM), s.MarginLeft(4)).OnClick(state.openTab)
	})
}
