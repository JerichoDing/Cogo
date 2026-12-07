package motion

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func playTime(tt *ui.Tester) time.Duration {
	const step = 16 * time.Millisecond
	elapsed := time.Duration(0)
	for tt.FrameRequested() && elapsed < 3*time.Second {
		tt.Frame()
		elapsed += step
	}
	return elapsed + step
}

func enterExitTimes(t *testing.T, tr s.Attr) (enter, exit time.Duration) {
	t.Helper()
	shown := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Show(shown, func() {
				ui.Box().Key("panel").Style(s.Width(120), s.Height(80), s.Background(s.RGB(30, 30, 30)), tr)
			})
		})
	}, 300, 300)
	shown.Set(true)
	tt.Frame()
	enter = playTime(tt)
	shown.Set(false)
	tt.Frame()
	exit = playTime(tt)
	return enter, exit
}

// The tester's frames land on display refreshes, so the frame that ends an animation comes up to
// one refresh (about 17 ms) after its duration.
func near(got, want time.Duration) bool {
	d := got - want
	return d >= 0 && d <= 25*time.Millisecond
}

func TestPresetEnterAndExitDurations(t *testing.T) {
	cases := []struct {
		name        string
		tr          s.Attr
		enter, exit time.Duration
	}{
		{"popup", Popup(), 150 * time.Millisecond, 75 * time.Millisecond},
		{"modal", Modal(), 220 * time.Millisecond, 120 * time.Millisecond},
		{"backdrop", Backdrop(), 180 * time.Millisecond, 180 * time.Millisecond},
		{"drawer", Drawer(Right), 300 * time.Millisecond, 220 * time.Millisecond},
		{"collapse", Collapse(), 200 * time.Millisecond, 200 * time.Millisecond},
		{"toast", Toast(Bottom), 400 * time.Millisecond, 400 * time.Millisecond},
	}
	for _, c := range cases {
		enter, exit := enterExitTimes(t, c.tr)
		if !near(enter, c.enter) || !near(exit, c.exit) {
			t.Errorf("%s plays %v in and %v out, want %v and %v", c.name, enter, exit, c.enter, c.exit)
		}
	}
}

func TestTooltipExitsFast(t *testing.T) {
	_, exit := enterExitTimes(t, Tooltip())
	if !near(exit, 100*time.Millisecond) {
		t.Errorf("tooltip exits in %v, want 100ms", exit)
	}
}

func TestDrawerComesFromItsSide(t *testing.T) {
	for _, side := range []Side{Left, Right, Top, Bottom} {
		shown := ui.NewSignal(false)
		var panel ui.Element
		tt := ui.NewTester(func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				ui.Show(shown, func() { panel = ui.Box().Style(s.Width(100), s.Height(100), Drawer(side), s.Background(s.Hex("#999"))) })
			})
		}, 400, 400)
		shown.Set(true)
		tt.Frame()
		start := panel.Bounds()
		tt.Advance(time.Second)
		end := panel.Bounds()
		if (side == Left && start.X >= end.X) || (side == Right && start.X <= end.X) || (side == Top && start.Y >= end.Y) || (side == Bottom && start.Y <= end.Y) {
			t.Errorf("side %v moved from %v to %v", side, start, end)
		}
	}
}
