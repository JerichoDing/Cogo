package home

import (
	"slices"
	"time"

	"github.com/JerichoDing/cogo/pkg/action"
	"github.com/JerichoDing/cogo/pkg/display"
	"github.com/JerichoDing/cogo/pkg/layout"
	"github.com/JerichoDing/cogo/pkg/lucide"
	"github.com/JerichoDing/cogo/pkg/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type showcase struct {
	width     *ui.Signal[float32]
	expanded  *ui.Signal[bool]
	active    int
	convs     []conversation
	draft     *ui.Signal[string]
	revision  *ui.Signal[int]
	streaming *ui.Signal[int]
	start     time.Time
	sent      int
}

func newShowcase() *showcase {
	convs := make([]conversation, len(conversations))
	for i, cv := range conversations {
		cv.messages = slices.Clone(cv.messages)
		convs[i] = cv
	}
	return &showcase{draft: ui.NewSignal(""), revision: ui.NewSignal(0), width: ui.NewSignal(float32(272)), expanded: ui.NewSignal(true), convs: convs, streaming: ui.NewSignal(len(convs[0].messages) - 1)}
}

// Showcase is the home page's live app: a chat client built from Cogo components.
func Showcase() {
	c := ui.Current()
	tk := theme.SurfaceTokens()
	root := ui.Row().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0), s.Align(s.Stretch), s.Background(tk.BgContainer))
	st := newShowcase()
	st.start = c.Now()
	root.Children(func() {
		layout.DraggableSideNav(st.width, st.expanded, layout.DraggableSideNavProps{
			MinWidth: 54,
			MaxWidth: 320,
			Header:   func(nav layout.SideNavState) { sideHeader(tk, nav) },
			Footer: func(layout.SideNavState) {
				ui.Row().Style(s.Padding(8, 9)).Children(func() {
					action.ActionIcon(lucide.Settings(), action.ActionIconProps{Title: "Settings"})
				})
			},
		}, func(nav layout.SideNavState) { ui.DynamicOn(st.revision.Get, func(int) { agentList(st, nav) }) })
		ui.DynamicOn(st.revision.Get, func(int) { chatPane(tk, st) })
	})
}

func sideHeader(tk *theme.Tokens, nav layout.SideNavState) {
	ui.Row().Style(s.Height(56), s.Padding(0, 9), s.Gap(10), s.Align(s.Center)).Children(func() {
		display.Avatar("🤯", display.AvatarProps{Size: 36, Background: tk.FillTertiary})
		if nav.Expanded {
			ui.Row().Style(s.Grow(1), s.Basis(0), s.Gap(4), s.Align(s.Center), s.Opacity(func() float32 { return 1 - nav.Collapse() })).Children(func() {
				ui.Text("Cogo").Style(s.FontWeight(600), s.SingleLine(true), s.Grow(1), s.Basis(0))
				action.ActionIcon(lucide.SquarePen(), action.ActionIconProps{Title: "New chat", Size: theme.Small})
			})
		}
	})
}

func agentAvatar(cv conversation, size float32, busy bool) ui.Element {
	state := display.AgentIdle
	if busy {
		state = display.AgentWorking
	}
	return display.AgentAvatar(display.AgentAvatarProps{Seed: cv.name, Shape: cv.shape, Color: cv.color,
		Size: size, State: state, Animated: true})
}

func agentList(st *showcase, nav layout.SideNavState) {
	items := make([]display.ListItem, len(st.convs))
	for i, cv := range st.convs {

		items[i] = display.ListItem{Key: cv.name, Label: cv.name, Description: cv.topic,
			Avatar: func() {
				ui.DynamicOn(func() bool { return i == st.active && st.streaming.Get() >= 0 }, func(busy bool) { agentAvatar(cv, 36, busy) })
			}}
	}
	ui.Column().Style(s.Padding(0, 0, 8, 0)).Children(func() {
		display.List(display.ListProps{Items: items, Active: st.convs[st.active].name, CollapseProgress: nav.Collapse, RailWidth: nav.RailWidth, OnSelect: func(name string) {
			for i, cv := range st.convs {
				if cv.name == name && i != st.active {
					st.active = i
					st.streaming.Set(-1)
					st.revision.Set(st.revision.Peek() + 1)
					return
				}
			}
		}})

	})
}
