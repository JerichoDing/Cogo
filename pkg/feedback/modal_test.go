package feedback

import (
	"testing"
	"time"

	"github.com/JerichoDing/cogo/pkg/internal/testkit"
	"github.com/JerichoDing/cogo/pkg/theme"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func modalTester(open *ui.Signal[bool], p ModalProps, oks *int) *ui.Tester {
	return ui.NewTester(testkit.Centered(func() {

		p.OnOK = func() { *oks++ }
		Modal(open, p, func() { ui.Text("Delete 3 files?") })
	}), 800, 600)
}

// A change made outside the view needs a frame before Advance has any due. The panel's pose runs in
// frames that only paint, and Find reads the boxes of the last build, so a frame is built once the
// pose has settled too.
func settle(tt *ui.Tester) {
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
}

func TestModalCentersItsPanelOverTheBackdrop(t *testing.T) {
	tk := theme.Light()
	open, oks := ui.NewSignal(true), 0
	tt := modalTester(open, ModalProps{Title: "Delete files", Width: 400}, &oks)
	settle(tt)
	for _, s := range []string{"Delete files", "Delete 3 files?", "OK", "Cancel"} {
		if !tt.HasText(s) {
			t.Errorf("no %q in %v", s, tt.Texts())
		}
	}
	ok, _ := tt.Find("OK")
	if right := ok.X + ok.W; right < 600-16-15 || right > 600-16 {
		t.Errorf("OK ends at %v, want at the panel's end 584 less the button's padding", right)
	}
	title, _ := tt.Find("Delete files")
	if title.X < 200+16-1 || title.X > 200+16+1 {
		t.Errorf("title at x %v, want 216", title.X)
	}
	want := testkit.Over(tk.BgLayout, tk.BgContainer.Alpha(0.6))
	if got := testkit.PixelAt(tt, 800, 5, 5); !testkit.Near(got, want) {
		t.Errorf("backdrop = %+v, want BgContainer at 60%% %+v", got, want)
	}
	if got := testkit.PixelAt(tt, 800, 210, title.Y+title.H/2); !testkit.Near(got, tk.BgElevated) {
		t.Errorf("panel = %+v, want BgElevated", got)
	}
}

func TestModalOkReportsWithoutClosingAndCancelCloses(t *testing.T) {
	open, oks := ui.NewSignal(true), 0
	tt := modalTester(open, ModalProps{Title: "Delete files"}, &oks)
	tt.Advance(time.Second)
	clickText(t, tt, "OK")
	if oks != 1 || !open.Get() {
		t.Fatalf("after OK: oks %d open %v, want 1 and still open", oks, open.Get())
	}
	clickText(t, tt, "Cancel")
	if open.Get() || oks != 1 {
		t.Errorf("after Cancel: open %v oks %d, want closed and no OK", open.Get(), oks)
	}
}

func TestModalDismissesWithEscapeBackdropAndClose(t *testing.T) {
	for name, dismiss := range map[string]func(tt *ui.Tester){
		"escape":   func(tt *ui.Tester) { tt.Key(0, ui.KeyEscape) },
		"backdrop": func(tt *ui.Tester) { tt.ClickAt(ui.Point{X: 10, Y: 10}) },
		"close": func(tt *ui.Tester) {
			info, ok := tt.AccessByRole(ui.RoleButton, "Close")
			if !ok {
				t.Fatal("no Close button")
			}
			tt.ClickAt(ui.Point{X: info.Bounds.X + info.Bounds.W/2, Y: info.Bounds.Y + info.Bounds.H/2})
		},
	} {
		open, oks := ui.NewSignal(true), 0
		tt := modalTester(open, ModalProps{Title: "Delete files"}, &oks)
		tt.Advance(time.Second)
		dismiss(tt)
		tt.Advance(time.Second)
		if open.Get() {
			t.Errorf("%s did not close the modal", name)
		}
	}
}

func TestModalTextsAndNoFooter(t *testing.T) {
	open, oks := ui.NewSignal(true), 0
	tt := modalTester(open, ModalProps{OkText: "Delete", CancelText: "Keep"}, &oks)
	tt.Advance(time.Second)
	if !tt.HasText("Delete") || !tt.HasText("Keep") || tt.HasText("OK") {
		t.Errorf("texts = %v, want Delete and Keep in place of OK and Cancel", tt.Texts())
	}
	tt = modalTester(open, ModalProps{NoFooter: true}, &oks)
	tt.Advance(time.Second)
	if tt.HasText("OK") || tt.HasText("Cancel") {
		t.Errorf("NoFooter still shows buttons: %v", tt.Texts())
	}
}

func darkest(tt *ui.Tester, width int, r ui.Rect) int {
	img := tt.Image()
	scale := float32(img.Bounds().Dx()) / float32(width)
	low := 255 * 3
	for x := r.X; x < r.X+r.W; x++ {
		for y := r.Y; y < r.Y+r.H; y++ {
			p := img.RGBAAt(int(x*scale), int(y*scale))
			low = min(low, int(p.R)+int(p.G)+int(p.B))
		}
	}
	return low
}

func TestModalAnimatesOut(t *testing.T) {
	open, oks := ui.NewSignal(true), 0
	tt := modalTester(open, ModalProps{Title: "Delete files"}, &oks)
	tt.Advance(time.Second)
	title, _ := tt.Find("Delete files")
	tt.Key(0, ui.KeyEscape)
	if low := darkest(tt, 800, title); low > 3*160 {
		t.Errorf("title gone at once (darkest %d), want the dialog animating out", low)
	}
	tt.Advance(time.Second)
	if low := darkest(tt, 800, title); low < 3*230 {
		t.Errorf("title still painted (darkest %d) after the exit", low)
	}
}

func leftInk(tt *ui.Tester, width int, r ui.Rect) float32 {
	img := tt.Image()
	scale := float32(img.Bounds().Dx()) / float32(width)
	for x := r.X - 6; x < r.X+r.W; x += 0.5 {
		for y := r.Y; y < r.Y+r.H; y++ {
			p := img.RGBAAt(int(x*scale), int(y*scale))
			if int(p.R)+int(p.G)+int(p.B) < 3*235 {
				return x
			}
		}
	}
	return -1
}

func TestModalPanelScalesInFromTheCenter(t *testing.T) {
	open, oks := ui.NewSignal(true), 0
	tt := modalTester(open, ModalProps{Title: "Delete files"}, &oks)
	settle(tt)
	title, _ := tt.Find("Delete files")
	rest := leftInk(tt, 800, title)
	for _, pass := range []string{"first", "again"} {
		open.Set(false)
		settle(tt)
		open.Set(true)
		tt.Frame()
		tt.Advance(30 * time.Millisecond)
		if start := leftInk(tt, 800, title); start-rest < 1 {
			t.Errorf("%s open: title ink at x %v, rest %v: want the panel scaled toward its center", pass, start, rest)
		}
		settle(tt)
		if end := leftInk(tt, 800, title); end != rest {
			t.Errorf("%s open: title ink settles at %v, want %v", pass, end, rest)
		}
	}
}

func TestModalPaintsItsExitAfterDismissal(t *testing.T) {
	open, oks := ui.NewSignal(true), 0
	tt := modalTester(open, ModalProps{Title: "Delete files"}, &oks)
	settle(tt)
	title, _ := tt.Find("Delete files")
	rest, restInk := leftInk(tt, 800, title), darkest(tt, 800, title)
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if open.Get() {
		t.Fatal("Escape did not report the modal closed")
	}
	if tt.HasText("Delete files") {
		t.Fatal("closing dialog is still accessible")
	}
	// MyGo detaches the live layer and paints its exit as a noninteractive layer.
	if ink := darkest(tt, 800, title); ink <= restInk || ink >= 3*230 {
		t.Errorf("early exit ink %d, want it between the open title (%d) and backdrop", ink, restInk)
	}
	if x := leftInk(tt, 800, title); x >= 0 && x < rest {
		t.Errorf("title moved away from the panel center: %v, was %v", x, rest)
	}
	tt.Advance(time.Second)
	tt.Frame()
	if tt.HasText("Delete files") {
		t.Error("dialog still built after its exit")
	}
}

func TestModalReopenedWhileClosingSettlesOpen(t *testing.T) {
	open, oks := ui.NewSignal(true), 0
	tt := modalTester(open, ModalProps{Title: "Delete files"}, &oks)
	settle(tt)
	title, _ := tt.Find("Delete files")
	rest := leftInk(tt, 800, title)
	tt.Key(0, ui.KeyEscape)
	tt.Advance(50 * time.Millisecond)
	open.Set(true)
	settle(tt)
	if !tt.HasText("Delete files") || leftInk(tt, 800, title) != rest {
		t.Errorf("reopened mid-exit: shown %v, ink %v, want shown at rest %v", tt.HasText("Delete files"), leftInk(tt, 800, title), rest)
	}
}

func TestModalHostTakesNoRoom(t *testing.T) {
	open := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(sty.Gap(20)).Children(func() {
			ui.Text("above")
			Modal(open, ModalProps{}, func() {})
			ui.Text("below")
		})
	}, 300, 200)
	a, _ := tt.Find("above")
	b, _ := tt.Find("below")
	if gap := b.Y - (a.Y + a.H); gap != 20 {
		t.Errorf("gap between siblings around a closed modal = %v, want 20", gap)
	}
}

func TestModalOpenedByAClickScalesIn(t *testing.T) {
	open, oks := ui.NewSignal(false), 0
	tt := ui.NewTester(testkit.Centered(func() {

		ui.ButtonBase().Style(sty.Width(120), sty.Height(32)).Label("Open").OnClick(func() {
			open.Set(true)
		})

		Modal(open, ModalProps{Title: "Delete files", OnOK: func() { oks++ }}, func() { ui.Text("Delete 3 files?") })
	}), 800, 600)
	open.Set(true)
	settle(tt)
	title, _ := tt.Find("Delete files")
	rest := leftInk(tt, 800, title)
	open.Set(false)
	settle(tt)
	info, ok := tt.AccessByRole(ui.RoleButton, "Open")
	if !ok {
		t.Fatal("no Open button")
	}
	tt.ClickAt(ui.Point{X: info.Bounds.X + info.Bounds.W/2, Y: info.Bounds.Y + info.Bounds.H/2})
	tt.Advance(30 * time.Millisecond)
	if start := leftInk(tt, 800, title); start-rest < 1 {
		t.Errorf("title ink at x %v 30 ms after the click, rest %v: want the panel scaled toward its center", start, rest)
	}
}

func clickText(t *testing.T, tt *ui.Tester, s string) {
	t.Helper()
	if err := tt.Click(s); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
}

func TestOpenModalRepaintsWithoutRemounting(t *testing.T) {
	open := ui.NewSignal(true)
	mounts := 0
	tt := ui.NewTester(func() {
		theme.Apply()
		Modal(open, ModalProps{Title: "Documents", Width: 400}, func() { mounts++; ui.Text("Draft") })
	}, 800, 600)
	settle(tt)
	title, _ := tt.Find("Documents")
	for _, dark := range []bool{true, false} {
		tt.SetDark(dark)
		settle(tt)
		tk := theme.Default().Tokens(dark)
		if got := testkit.PixelAt(tt, 800, 210, title.Y+title.H/2); !testkit.Near(got, tk.BgElevated) {
			t.Errorf("dark=%t: panel %+v, want %+v", dark, got, tk.BgElevated)
		}
		if got, want := testkit.PixelAt(tt, 800, 5, 5), testkit.Over(tk.BgLayout, tk.BgContainer.Alpha(.6)); !testkit.Near(got, want) {
			t.Errorf("dark=%t: backdrop %+v, want %+v", dark, got, want)
		}
	}
	if !open.Peek() || mounts != 1 {
		t.Errorf("open=%t, content mounted %d times", open.Peek(), mounts)
	}
}
