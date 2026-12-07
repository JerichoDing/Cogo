package field

import (
	"slices"

	"github.com/JerichoDing/cogo/pkg/action"
	"github.com/JerichoDing/cogo/pkg/display"
	"github.com/JerichoDing/cogo/pkg/internal/l10n"
	"github.com/JerichoDing/cogo/pkg/lucide"
	"github.com/JerichoDing/cogo/pkg/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type HotkeyInputProps struct {
	// Placeholder shows while no shortcut is set: "Press keys to record shortcut" when empty.
	Placeholder string
	// ResetValue is the default shortcut; a reset button brings it back while the value differs.
	ResetValue string
	// AllowClear adds a button that removes the shortcut.
	AllowClear bool
	// Conflicts are shortcuts taken elsewhere, which recording refuses.
	Conflicts []string
	// OnConflict runs with a refused shortcut.
	OnConflict func(keys string)
	// Platform names the keys and picks what mod means, as display.HotkeyProps's.
	Platform display.HotkeyPlatform
	// Variant picks the surface, as Input's.
	Variant InputVariant
	// Disabled keeps the shortcut from changing.
	Disabled bool
}

// HotkeyInput records a keyboard shortcut into value.Get(), written as display.Hotkey takes it: focus
// it and press the keys. A shortcut needs a modifier and one other key, and may not be one of
// p.Conflicts. It returns the focusable control.
func HotkeyInput(value *ui.Signal[string], p HotkeyInputProps) ui.Element {
	tk := theme.SurfaceTokens()
	col := ui.Column().Style(s.Gap(8), s.Width(s.Fill))
	var control ui.Element
	col.Children(func() {
		box := ui.Row().Style(s.MinHeight(32), s.Padding(0, 12, 0, 12), s.Gap(8), s.Radius(tk.BorderRadius), s.Align(s.Center), s.FontSize(14), s.TextColor(tk.Text), fieldTransition)
		errorKey := ui.NewSignal("")
		box.Children(func() {
			control = ui.ButtonBase().Role(ui.RoleTextField).Style(s.Grow(1), s.MinWidth(0), s.AlignSelf(s.Stretch), s.Align(s.Center), s.Justify(s.Start), s.Cursor(s.CursorText)).FocusRing(false)
			if p.Disabled {
				control.Disabled(true).Style(s.Cursor(s.CursorNotAllowed))
				box.Style(ui.LiveOpacity(0.5))
			}
			control.OnKey(func(ev ui.KeyEvent) bool {
				if p.Disabled {
					return false
				}
				if ev.Key == ui.KeyTab && ev.Mods&^ui.Shift == 0 {
					return false
				}
				keys, ok := display.FormatHotkey(ev.Mods, ev.Key, p.Platform)
				if !ok {
					return true
				}
				mods, _, _ := display.HotkeyBinding(keys, p.Platform)
				errorKey.Set("")
				switch {
				case mods == 0:
					errorKey.Set("hotkeyInvalid")
				case slices.Contains(p.Conflicts, keys) && keys != p.ResetValue:
					errorKey.Set("hotkeyConflict")
					if p.OnConflict != nil {
						p.OnConflict(keys)
					}
				default:
					value.Set(keys)
				}
				return true
			})

			control.Children(func() {
				ui.Dynamic(func() {
					if value.Get() == "" {
						placeholder := p.Placeholder
						if placeholder == "" {
							placeholder = l10n.Text("hotkeyPlaceholder")
						}
						ui.Text(placeholder).Style(s.TextColor(tk.TextDescription), s.SingleLine(true))
						return
					}
					display.Hotkey(value.Get(), display.HotkeyProps{Platform: p.Platform})
				})
			})
			ui.Dynamic(func() {
				keys := value.Get()
				if control.Focused() || keys == "" || p.Disabled {
					return
				}
				ui.Row().Style(s.Gap(4), s.Margin(0, -6, 0, 0)).Children(func() {
					if p.ResetValue != "" && keys != p.ResetValue {
						action.ActionIcon(lucide.Undo2(), action.ActionIconProps{Size: theme.Small, Variant: action.ActionIconFilled, Title: l10n.Text("hotkeyReset")}).OnClick(func() {
							value.Set(p.ResetValue)
							errorKey.Set("")
						})
					}
					if p.AllowClear {
						action.ActionIcon(lucide.X(), action.ActionIconProps{Size: theme.Small, Variant: action.ActionIconFilled, Title: l10n.Text("hotkeyClear")}).OnClick(func() {
							value.Set("")
							errorKey.Set("")
						})
					}
				})
			})
		})
		styleField(box, p.Variant, nil, nil)
		box.Style(s.Dynamic(func() s.Attr {
			if errorKey.Get() != "" {
				return s.BorderColor(tk.Error)
			}
			return s.Of()
		}))
		ui.Dynamic(func() {
			if k := errorKey.Get(); k != "" {
				ui.Text(l10n.Text(k)).Style(s.FontSize(12), s.TextColor(tk.Error))
			}
		})

	})
	return control
}
