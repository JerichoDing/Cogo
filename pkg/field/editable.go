package field

import (
	"github.com/JerichoDing/cogo/pkg/action"
	"github.com/JerichoDing/cogo/pkg/internal/l10n"
	"github.com/JerichoDing/cogo/pkg/lucide"
	"github.com/JerichoDing/cogo/pkg/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type EditableTextProps struct {
	// NoEditIcon hides the edit button beside the text; editing then starts by setting editing.
	NoEditIcon bool
	// Variant picks the editing field's surface, as Input's.
	Variant InputVariant
	// Size sets the height (24, 32 or 40), as Input's.
	Size theme.Size
	// OnChangeEnd runs with the new text when an edit is saved.
	OnChangeEnd func(text string)
}

// EditableText shows value as text with an edit button; while editing it is a field holding a
// draft, which Enter or the save button writes to value and Escape drops. A changed draft shows
// buttons to reset and save it.
func EditableText(value *ui.Signal[string], editing *ui.Signal[bool], p EditableTextProps) ui.Element {
	tk := theme.SurfaceTokens()
	root := ui.Row().Style(s.Gap(8), s.Align(s.Center), s.Width(s.Fill))
	root.Children(func() {
		ui.Show(editing, func() {
			draft := ui.NewSignal(value.Peek())
			save := func() {
				value.Set(draft.Peek())
				editing.Set(false)
				if p.OnChangeEnd != nil {
					p.OnChangeEnd(draft.Peek())
				}
			}
			field := fieldRow(tk, p.Size).Style(s.Grow(1), s.Gap(8))
			field.Children(func() {
				input := ui.TextInputBase(draft).OnSubmit(save)
				input.Style(s.Grow(1), s.MinWidth(0)).FocusRing(false).AutoFocus().OnKey(func(ev ui.KeyEvent) bool {
					if ev.Key != ui.KeyEscape {
						return false
					}
					editing.Set(false)
					return true
				})
				ui.Show(func() bool { return draft.Get() != value.Get() }, func() {
					action.ActionIcon(lucide.RotateCcw(), action.ActionIconProps{Size: theme.Small, Title: l10n.Text("reset")}).OnClick(func() { draft.Set(value.Peek()) })
					action.ActionIcon(lucide.Save(), action.ActionIconProps{Size: theme.Small, Title: l10n.Text("submit"), Variant: action.ActionIconFilled}).OnClick(save)
				})
			})
			styleField(field, p.Variant, nil, nil)
		}, func() {
			ui.Text(value).Style(s.SingleLine(true), s.MinWidth(0))
			if !p.NoEditIcon {
				action.ActionIcon(lucide.PenLine(), action.ActionIconProps{Size: theme.Small, Title: l10n.Text("edit")}).OnClick(func() { editing.Set(true) })
			}
		})
	})
	return root
}
