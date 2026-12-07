package choice

import (
	"slices"
	"testing"
	"time"

	"github.com/JerichoDing/cogo/pkg/internal/testkit"
	"github.com/JerichoDing/cogo/pkg/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func toggleTester(sel *ui.Signal[[]string], p ToggleGroupProps) *ui.Tester {
	p.Items = []ToggleItem{{Value: "b", Label: "Bold"}, {Value: "i", Label: "Italic"}, {Value: "u", Label: "Underline"}}
	return ui.NewTester(testkit.Centered(func() { ToggleGroup(sel, p) }), 400, 100)
}

func TestToggleGroupSingle(t *testing.T) {
	sel := ui.NewSignalFunc([]string{"b"}, slices.Equal)
	tt := toggleTester(sel, ToggleGroupProps{})
	tt.Click("Italic")
	tt.Frame()
	if !slices.Equal(sel.Get(), []string{"i"}) {
		t.Fatalf("single: %v after clicking Italic, want [i]", sel.Get())
	}
	tt.Click("Italic")
	tt.Frame()
	if len(sel.Get()) != 0 {
		t.Errorf("single: %v after clicking Italic again, want none", sel.Get())
	}
}

func TestToggleGroupMultiple(t *testing.T) {
	sel := ui.NewSignalFunc([]string{"b"}, slices.Equal)
	tt := toggleTester(sel, ToggleGroupProps{Multiple: true})
	tt.Click("Underline")
	tt.Frame()
	if !slices.Equal(sel.Get(), []string{"b", "u"}) {
		t.Fatalf("multiple: %v, want [b u] in item order", sel.Get())
	}
	tt.Click("Bold")
	tt.Frame()
	if !slices.Equal(sel.Get(), []string{"u"}) {
		t.Errorf("multiple: %v after clicking Bold, want [u]", sel.Get())
	}
}

func TestToggleGroupPressedLook(t *testing.T) {
	sel := ui.NewSignalFunc([]string{"b"}, slices.Equal)
	tt := toggleTester(sel, ToggleGroupProps{})
	tt.MoveTo(ui.Point{X: 0, Y: 0})
	b, _ := tt.Find("Bold")
	i, _ := tt.Find("Italic")
	for _, dark := range []bool{false, true, false} {
		tt.SetDark(dark)
		tt.Advance(time.Second)
		tk := theme.Default().Tokens(dark)
		if got := testkit.PixelAt(tt, 400, b.X+3, b.Y+b.H/2); !testkit.Near(got, testkit.Over(tk.BgLayout, tk.FillSecondary)) {
			t.Errorf("pressed item %+v, want FillSecondary", got)
		}
		if got := testkit.PixelAt(tt, 400, i.X+3, i.Y+i.H/2); testkit.Near(got, testkit.Over(tk.BgLayout, tk.FillSecondary)) {
			t.Errorf("unpressed item has the pressed fill")
		}
		if got := testkit.PixelAt(tt, 400, b.X+b.W+0.5, b.Y+b.H/2); !testkit.Near(got, testkit.Over(tk.BgLayout, tk.BorderSecondary)) {
			t.Errorf("divider between items %+v, want BorderSecondary", got)
		}
	}
}

func TestToggleGroupHugsItsItems(t *testing.T) {
	tk := theme.Light()
	sel := ui.NewSignalFunc([]string{}, slices.Equal)
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(400)).Children(func() {
			ToggleGroup(sel, ToggleGroupProps{Items: []ToggleItem{{Value: "a", Label: "A"}, {Value: "b", Label: "B"}}})
		})
	}, 400, 100)
	b, _ := tt.Find("B")
	if got := testkit.PixelAt(tt, 400, 399.5, b.Y+b.H/2); !testkit.Near(got, tk.BgLayout) {
		t.Errorf("group border at the column's right edge %+v: want the group as wide as its items", got)
	}
}
