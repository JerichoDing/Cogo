package overlay

import (
	"testing"
	"time"

	"github.com/JerichoDing/cogo/pkg/internal/testkit"
	"github.com/JerichoDing/cogo/pkg/theme"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func popoverTester(open *ui.Signal[bool], p PopoverProps) *ui.Tester {
	return ui.NewTester(testkit.Centered(func() {
		anchor := ui.ButtonBase().Style(sty.Width(80), sty.Height(32), sty.Background(sty.RGB(200, 200, 200))).Label("Share")
		Popover(anchor, open, p, func() { ui.Text("Invite people") })
	}), 400, 300)
}

func TestPopoverOpensFromItsAnchorAndClosesOutside(t *testing.T) {
	open := ui.NewSignal(false)
	tt := popoverTester(open, PopoverProps{})
	if tt.HasText("Invite people") {
		t.Fatal("content shows while closed")
	}
	tt.ClickAt(ui.Point{X: 200, Y: 150})
	tt.Advance(time.Second)
	if !open.Get() {
		t.Fatal("clicking the anchor did not open the popover")
	}
	r, ok := tt.Find("Invite people")
	if !ok {
		t.Fatal("no content while open")
	}
	if anchorTop := float32(150 - 16); r.Y+r.H > anchorTop-6-12 {
		t.Errorf("content at %+v, want above the anchor past the 6 DIP gap and 12 DIP padding", r)
	}
	tt.ClickAt(ui.Point{X: 10, Y: 290})
	tt.Advance(time.Second)
	if open.Get() {
		t.Error("pressing outside did not close the popover")
	}
}

func TestPopoverClosesWhenItsAnchorIsClickedAgainOrEscape(t *testing.T) {
	open := ui.NewSignal(true)
	tt := popoverTester(open, PopoverProps{Placement: Bottom})
	tt.Advance(time.Second)
	tt.ClickAt(ui.Point{X: 200, Y: 150})
	tt.Advance(time.Second)
	if open.Get() {
		t.Fatal("clicking the anchor of an open popover did not close it")
	}
	open.Set(true)
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if open.Get() {
		t.Error("Escape did not close the popover")
	}
}

func TestPopoverPanelLook(t *testing.T) {
	tk := theme.Light()
	open := ui.NewSignal(true)
	tt := popoverTester(open, PopoverProps{Placement: Bottom})
	tt.Advance(time.Second)
	r, ok := tt.Find("Invite people")
	if !ok {
		t.Fatal("no content")
	}
	if r.Y < 150+16+6+12-1 {
		t.Errorf("content at %+v, want below the anchor past the gap and padding", r)
	}
	if got := testkit.PixelAt(tt, 400, r.X-6, r.Y+r.H/2); !testkit.Near(got, tk.BgElevated) {
		t.Errorf("panel padding = %+v, want BgElevated %+v", got, tk.BgElevated)
	}
}

func TestPopoverAnimatesOutAfterClosing(t *testing.T) {
	open := ui.NewSignal(true)
	tt := popoverTester(open, PopoverProps{Placement: Bottom})
	tt.Advance(time.Second)
	r, _ := tt.Find("Invite people")
	x, y := r.X-6, r.Y+r.H/2
	bg := testkit.PixelAt(tt, 400, 5, 5)
	tt.Key(0, ui.KeyEscape)
	tt.Advance(20 * time.Millisecond)
	if got := testkit.PixelAt(tt, 400, x, y); testkit.Near(got, bg) {
		t.Error("panel gone at once, want it animating out")
	}
	tt.Advance(time.Second)
	if got := testkit.PixelAt(tt, 400, x, y); !testkit.Near(got, bg) {
		t.Errorf("panel still painted %+v after its exit", got)
	}
}

func TestPopoverPanelTakesTheWindowsConfig(t *testing.T) {
	light, dark := *theme.Light(), *theme.Dark()
	light.BgElevated = sty.Hex("#f2f4f8")
	cfg := theme.NewConfig(light, dark)
	open := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		cfg.Apply()
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Align(sty.Center), sty.Justify(sty.Center), sty.Padding(20)).Children(func() {
			anchor := ui.ButtonBase().Style(sty.Width(80), sty.Height(32), sty.Background(sty.RGB(200, 200, 200))).Label("Share")
			Popover(anchor, open, PopoverProps{Placement: Bottom}, func() { ui.Text("Invite people") })
		})
	}, 400, 300)
	tt.Advance(time.Second)
	r, ok := tt.Find("Invite people")
	if !ok {
		t.Fatal("no content")
	}
	if got := testkit.PixelAt(tt, 400, r.X-6, r.Y+r.H/2); !testkit.Near(got, light.BgElevated) {
		t.Errorf("panel = %+v, want the Config's BgElevated %+v", got, light.BgElevated)
	}
}
