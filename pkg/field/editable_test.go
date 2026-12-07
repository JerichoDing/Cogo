package field

import (
	"testing"

	"github.com/JerichoDing/cogo/pkg/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func editableTester(v *ui.Signal[string], editing *ui.Signal[bool], p EditableTextProps) *ui.Tester {
	return ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(style.Padding(20), style.Width(360)).Children(func() { EditableText(v, editing, p) })
	}, 400, 200)
}

func TestEditableTextEditsAndSaves(t *testing.T) {
	v, editing := ui.NewSignal("Cogo"), ui.NewSignal(false)
	var ended []string
	tt := editableTester(v, editing, EditableTextProps{OnChangeEnd: func(s string) { ended = append(ended, s) }})
	if !tt.HasText("Cogo") {
		t.Fatalf("texts %q", tt.Texts())
	}
	clickRole(t, tt, ui.RoleButton, "Edit")
	if !editing.Get() {
		t.Fatal("Edit did not start editing")
	}
	tt.Type(" UI")
	tt.Frame()
	if v.Get() != "Cogo" {
		t.Errorf("value %q changed before saving", v.Get())
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Reset"); !ok {
		t.Error("no Reset button with a changed draft")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if v.Get() != "Cogo UI" || editing.Get() || len(ended) != 1 {
		t.Errorf("after Enter: value %q editing %v ended %q", v.Get(), editing.Get(), ended)
	}
}

func TestEditableTextEscapeCancels(t *testing.T) {
	v, editing := ui.NewSignal("Cogo"), ui.NewSignal(false)
	tt := editableTester(v, editing, EditableTextProps{})
	clickRole(t, tt, ui.RoleButton, "Edit")
	tt.Type("!!")
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if v.Get() != "Cogo" || editing.Get() {
		t.Errorf("after Escape: value %q editing %v", v.Get(), editing.Get())
	}
	editing.Set(true)
	tt.Frame()
	if info, _ := tt.AccessByRole(ui.RoleTextField, ""); info.Value != "Cogo" {
		t.Errorf("editing started from outside shows %q, want the value, not the cancelled draft", info.Value)
	}
}
