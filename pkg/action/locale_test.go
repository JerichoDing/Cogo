package action

import (
	"testing"

	"github.com/JerichoDing/cogo/pkg/internal/testkit"
	"github.com/egoist/mygo/ui"
)

func TestCopyButtonSpeaksChinese(t *testing.T) {
	tt := ui.NewTester(testkit.Centered(func() { CopyButton("x", CopyButtonProps{}) }), 300, 100)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "复制"); !ok {
		t.Errorf("no 复制 button in %+v", tt.AccessAll())
	}
}
