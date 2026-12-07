package main

import (
	"github.com/JerichoDing/cogo/pkg/form"
	"github.com/egoist/mygo/ui"
)

const (
	routeHome          = "home"
	routeSearch        = "search"
	routeTasks         = "tasks"
	routeProjects      = "projects"
	routeDocs          = "docs"
	routeNotifications = "notifications"
	routeSettings      = "settings"
)

type tab struct {
	history []string
	at      int
}

func (t *tab) route() string { return t.history[t.at] }

type settings struct {
	Name     string
	Language string
	Notify   bool
}

var defaultSettings = settings{Name: "Ada", Notify: true}

type app struct {
	navigation   *ui.Signal[uint64]
	tabs         []*tab
	active       int
	sidebarWidth *ui.Signal[float32]
	sidebarOpen  *ui.Signal[bool]
	workspace    *ui.Signal[string]
	switcherOpen *ui.Signal[bool]
	historyOpen  *ui.Signal[bool]
	mode         *ui.Signal[string]
	modeOpen     *ui.Signal[bool]
	model        *ui.Signal[string]
	modelOpen    *ui.Signal[bool]
	folded       map[string]bool
	homeTab      *ui.Signal[int]
	draft        *ui.Signal[string]
	settings     *form.Form[settings]
	prefs        settings
	saved        *ui.Signal[bool]
}

func newApp() *app {
	return &app{navigation: ui.NewSignal(uint64(0)), tabs: []*tab{newTab()}, folded: map[string]bool{},
		sidebarWidth: ui.NewSignal(float32(240)),
		sidebarOpen:  ui.NewSignal(true),
		historyOpen:  ui.NewSignal(false),
		switcherOpen: ui.NewSignal(false),
		modeOpen:     ui.NewSignal(false),
		modelOpen:    ui.NewSignal(false),
		draft:        ui.NewSignal(""),
		mode:         ui.NewSignal("agent"),
		model:        ui.NewSignal("Cogo Default"),
		workspace:    ui.NewSignal("Cogo"),
		homeTab:      ui.NewSignal(0),
		saved:        ui.NewSignal(false),

		settings: form.New(defaultSettings),
		prefs:    defaultSettings,
	}
}

func newTab() *tab { return &tab{history: []string{routeHome}} }

func (a *app) tab() *tab { return a.tabs[a.active] }

func (a *app) current() string { return a.tab().route() }

func (a *app) navigate(route string) {
	defer a.changed()
	t := a.tab()
	if t.route() == route {
		return
	}
	t.history = append(t.history[:t.at+1], route)
	t.at++
}

func (a *app) canBack() bool { return a.tab().at > 0 }

func (a *app) canForward() bool { t := a.tab(); return t.at < len(t.history)-1 }

func (a *app) back() {
	defer a.changed()
	if a.canBack() {
		a.tab().at--
	}
}

func (a *app) forward() {
	defer a.changed()
	if a.canForward() {
		a.tab().at++
	}
}

func (a *app) goTo(i int) {
	defer a.changed()
	if t := a.tab(); i >= 0 && i < len(t.history) {
		t.at = i
	}
}

func (a *app) openTab() {
	defer a.changed()
	a.tabs = append(a.tabs, newTab())
	a.active = len(a.tabs) - 1
}

func (a *app) activate(i int) {
	defer a.changed()
	if i >= 0 && i < len(a.tabs) {
		a.active = i
	}
}

func (a *app) closeTab(i int) {
	defer a.changed()
	if len(a.tabs) <= 1 || i < 0 || i >= len(a.tabs) {
		return
	}
	a.tabs = append(a.tabs[:i], a.tabs[i+1:]...)
	if a.active > i || a.active == len(a.tabs) {
		a.active--
	}
}

func (a *app) changed() { a.navigation.Set(a.navigation.Peek() + 1) }
