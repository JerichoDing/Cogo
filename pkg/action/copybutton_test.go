package action

import (
	"testing"
	"time"

	"github.com/JerichoDing/cogo/pkg/internal/testkit"
	"github.com/egoist/mygo/ui"
)

func TestCopyButtonCopiesAndConfirms(t *testing.T) {
	tt := ui.NewTester(testkit.Centered(func() { CopyButton("go get github.com/JerichoDing/cogo", CopyButtonProps{}) }), 300, 100)
	info, ok := tt.AccessByRole(ui.RoleButton, "Copy")
	if !ok {
		t.Fatal("no Copy button")
	}
	tt.ClickAt(ui.Point{X: info.Bounds.X + info.Bounds.W/2, Y: info.Bounds.Y + info.Bounds.H/2})
	tt.Frame()
	if got := tt.Clipboard(); got != "go get github.com/JerichoDing/cogo" {
		t.Errorf("clipboard %q", got)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Copied"); !ok {
		t.Error("button does not say Copied after copying")
	}
	tt.Advance(2100 * time.Millisecond)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "Copy"); !ok {
		t.Error("button still says Copied after 2 seconds")
	}
}
