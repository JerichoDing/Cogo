package home

import (
	"testing"

	"github.com/JerichoDing/cogo/pkg/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestBannerIsARoundedCardWithTheHeadline(t *testing.T) {
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Hex("#FFFFFF"))).Children(func() { Banner() })
	}, 1474, 602)
	tt.SetDark(true)
	tt.Frame()
	head, ok := tt.Find(ogHeadline[0])
	if !ok || head.X != 64 || head.H < 60 {
		t.Errorf("headline %+v, want a large line at x 64", head)
	}
	img := tt.Image()
	if c := img.RGBAAt(0, 0); c.R < 240 || c.G < 240 || c.B < 240 {
		t.Errorf("corner pixel %+v, want the page showing through the rounded corner", c)
	}
	if c := img.RGBAAt(30, 300); c.R > 40 || c.G > 40 || c.B > 40 {
		t.Errorf("left edge pixel %+v, want the dark card", c)
	}
}
