package main

import (
	"strings"

	"github.com/JerichoDing/cogo/pkg/feedback"
	"github.com/JerichoDing/cogo/pkg/field"
	"github.com/JerichoDing/cogo/pkg/lucide"
	"github.com/JerichoDing/cogo/pkg/overlay"
	"github.com/JerichoDing/cogo/pkg/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var sendGlyph = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 14 14"><path fill="currentColor" d="M.743 3.773c-.818-.555-.422-1.834.567-1.828l11.496.074a1 1 0 01.837 1.538l-6.189 9.689c-.532.833-1.822.47-1.842-.518L5.525 8.51a1 1 0 01.522-.9l1.263-.686a.808.808 0 00-.772-1.42l-1.263.686a1 1 0 01-1.039-.051L.743 3.773z"/></svg>`))

var (
	modelChoices = []overlay.MenuItem{{Key: "Cogo Default", Label: "Cogo Default"}, {Key: "Cogo Fast", Label: "Cogo Fast"}}
)

func composer() {
	tk := theme.SurfaceTokens()
	card(tk)
}

func card(tk *theme.Tokens) {
	ui.Column().Style(s.Radius(tk.BorderRadiusLG), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(tk.BgElevated), s.ZIndex(1), s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 2, Spread: 0, Color: s.RGBA(0, 0, 0, 0.03)}, s.BoxShadow{X: 0, Y: 12, Blur: 32, Spread: 0, Color: s.RGBA(0, 0, 0, 0.04)})).
		Children(func() {
			// The borderless text area keeps a transparent 1 DIP border; the margin cancels it so the text
			// sits at Cogo's 12 DIP editor padding.
			ui.Box().Style(s.MinHeight(108), s.Margin(-1, -1, 0, -1)).Children(func() {
				field.TextArea(state.draft, field.TextAreaProps{
					Variant:     field.InputBorderless,
					Placeholder: tr().ComposerPlaceholder(),
					MinRows:     4,
					MaxRows:     12,
				}).Label(tr().ComposerPlaceholder()).Style(s.Padding(0), s.FontSize(14), s.LineHeight(1.4), s.LetterSpacing(0.28))
			})
			ui.Row().Style(s.Padding(4, 8, 8, 8), s.Gap(4), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
				ui.Row().Style(s.Gap(2), s.Align(s.Center)).Children(func() {
					ui.DynamicOn(state.mode.Get, func(mode string) { modeSelect(tk, mode) })
					plusButton(tk)
				})
				ui.Row().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
					modelChip(tk)
					sendButton(tk)
				})
			})
		})
}

func chipLook(t ui.Element, tk *theme.Tokens, open *ui.Signal[bool], height, radius float32) {
	t.Style(s.Direction(s.Horizontal), s.Height(height), s.PaddingX(8), s.Gap(6), s.Align(s.Center), s.Radius(radius), s.FontSize(12), s.TextColor(tk.TextSecondary), s.Cursor(s.CursorPointer))
	t.Style(s.Hover(s.Background(tk.FillSecondary), s.TextColor(tk.Text)))
	t.Style(s.When(open.Get, s.Background(tk.FillSecondary), s.TextColor(tk.Text)))
}

func modeSelect(tk *theme.Tokens, mode string) {
	open := state.modeOpen
	m := tr()
	modes := []overlay.MenuItem{
		{Key: "agent", Label: m.ComposerModeAgent(), Icon: lucide.Infinity()},
		{Key: "task", Label: m.ComposerModeTask(), Icon: lucide.ListTodo()},
	}
	current := modes[0]
	if mode == "task" {
		current = modes[1]
	}
	overlay.DropdownMenu(open, overlay.DropdownMenuProps{Items: modes, OnSelect: state.mode.Set}, func(t ui.Element) {
		chipLook(t.Label(m.ComposerMode()), tk, open, 32, tk.BorderRadius)
		t.Children(func() {
			ui.Icon(current.Icon).Style(s.FontSize(14))
			ui.Text(current.Label)
			ui.Icon(lucide.ChevronDown()).Style(s.FontSize(12))
		})
	})
}

func plusButton(tk *theme.Tokens) {
	b := ui.ButtonBase().Label(tr().ComposerAttach()).Style(s.Width(32), s.Height(32), s.Radius(16), s.Align(s.Center), s.Justify(s.Center), s.Margin(0, 0, 0, 6), s.TextColor(tk.TextTertiary), s.Cursor(s.CursorPointer))
	b.Style(s.Hover(s.Background(tk.FillSecondary), s.TextColor(tk.TextSecondary)))
	b.Children(func() { ui.Icon(lucide.Plus()).Style(s.FontSize(18)) })
}

func modelChip(tk *theme.Tokens) {
	open := state.modelOpen
	overlay.DropdownMenu(open, overlay.DropdownMenuProps{Items: modelChoices, OnSelect: state.model.Set}, func(t ui.Element) {
		chipLook(t.Label(tr().ComposerModel()), tk, open, 28, tk.BorderRadiusSM)

		t.Children(func() {
			ui.Text(state.model).Style(s.MaxWidth(200), s.SingleLine(true))
			ui.Text(tr().ComposerEffortHigh()).Style(s.TextColor(tk.TextTertiary), s.When(open.Get, s.TextColor(tk.TextSecondary)))
			ui.Icon(lucide.ChevronDown()).Style(s.FontSize(12))
		})
	})
}

func sendButton(tk *theme.Tokens) {
	empty := func() bool { return strings.TrimSpace(state.draft.Get()) == "" }
	b := ui.ButtonBase().Label(tr().ComposerSend()).Disabled(empty).Style(s.Width(32), s.Height(32), s.Radius(16), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer), s.Background(tk.Primary), s.TextColor(tk.BgLayout), s.Hover(s.Background(tk.PrimaryHover)), s.Disabled(s.Cursor(s.CursorNotAllowed)))
	b.Children(func() { ui.Icon(sendGlyph).Style(s.FontSize(13)) })
	b.OnClick(func() {
		feedback.ShowToast(feedback.ToastProps{Title: tr().ComposerSent(), Description: state.draft.Get(), Type: feedback.ToastSuccess})
		state.draft.Set("")
	})
}
