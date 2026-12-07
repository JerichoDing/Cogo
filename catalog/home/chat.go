package home

import (
	"strings"
	"time"

	"github.com/JerichoDing/cogo/pkg/action"
	"github.com/JerichoDing/cogo/pkg/field"
	"github.com/JerichoDing/cogo/pkg/lucide"
	"github.com/JerichoDing/cogo/pkg/markdown"
	"github.com/JerichoDing/cogo/pkg/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const streamStep = 12 * time.Millisecond

func chatPane(tk *theme.Tokens, st *showcase) {
	cv := st.convs[st.active]
	ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0)).Children(func() {
		ui.Row().Style(s.Height(56), s.NoShrink(true), s.Padding(0, 20, 0, 20), s.Gap(10), s.Align(s.Center), s.BorderColor(tk.BorderSecondary), s.BorderWidth(0, 0, 1, 0)).Children(func() {
			ui.DynamicOn(func() bool { return st.streaming.Get() >= 0 }, func(busy bool) { agentAvatar(cv, 32, busy) })
			ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0)).Children(func() {
				ui.Text(cv.name).Style(s.FontWeight(600), s.SingleLine(true))
				ui.Text(cv.topic).Style(s.FontSize(12), s.TextColor(tk.TextTertiary), s.SingleLine(true))
			})
			action.ActionIcon(lucide.Share2(), action.ActionIconProps{Title: "Share"})
			action.ActionIcon(lucide.Ellipsis(), action.ActionIconProps{Title: "More"})
		})
		ui.ScrollView().Key("messages-"+cv.name).Style(s.Grow(1), s.Basis(0)).Children(func() {
			ui.Column().Style(s.Align(s.Center), s.Padding(24, 24, 8, 24)).Children(func() {
				ui.Column().Style(s.Width(720), s.MaxWidth(s.Percent(100)), s.Gap(24)).Children(func() {
					for i, m := range cv.messages {
						messageRow(tk, st, cv, i, m)
					}
				})
			})
		})
		composer(tk, st)
	})
}

// stream publishes UTF-8 prefixes and cancels its timer if the conversation is closed.
func stream(text string, start time.Time) (*ui.Signal[string], *ui.Signal[bool]) {
	c := ui.Current()
	part, done := ui.NewSignal(""), ui.NewSignal(false)
	var tick func()
	var cancel func()
	tick = func() {
		n := int(c.Now().Sub(start) / streamStep)
		if n >= len(text) {
			part.Set(text)
			done.Set(true)
			return
		}
		for n > 0 && n < len(text) && text[n]&0xc0 == 0x80 {
			n++
		}
		part.Set(text[:n])
		cancel = c.After(16*time.Millisecond, tick)
	}
	tick()
	ui.OnCleanup(func() {
		if cancel != nil {
			cancel()
		}
	})
	return part, done
}

func messageRow(tk *theme.Tokens, st *showcase, cv conversation, i int, m message) {
	if m.user {
		ui.Row().Style(s.Justify(s.End)).Children(func() {
			ui.Box().Style(s.Padding(10, 14), s.Radius(tk.BorderRadiusLG), s.Background(tk.FillTertiary), s.MaxWidth(s.Percent(80))).Children(func() {
				ui.Text(m.text).Style(s.LineHeight(1.6))
			})
		})
		return
	}
	live := i == st.streaming.Peek()

	ui.Row().Style(s.Gap(12), s.Align(s.Start)).Children(func() {
		ui.DynamicOn(func() bool { return i == st.streaming.Get() }, func(busy bool) { agentAvatar(cv, 32, busy) })
		ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Padding(4, 0, 0, 0)).Children(func() {
			if !live {
				markdown.Markdown(m.text, markdown.MarkdownProps{Variant: markdown.Chat})
				return
			}
			text, done := stream(m.text, st.start)
			md := markdown.Markdown(text, markdown.MarkdownProps{Variant: markdown.Chat, Animated: true, Done: done.Get})
			ui.Effect(func() { text.Get(); md.ScrollIntoView(ui.ScrollIntoViewOptions{}) })
			ui.Watch(func() bool { return done.Get() && md.Revealed().Get() }, func(finished, _ bool) {
				if finished {
					st.streaming.Set(-1)
				}
			})

		})
	})
}

func composer(tk *theme.Tokens, st *showcase) {
	ui.Column().Style(s.NoShrink(true), s.Align(s.Center), s.Padding(8, 24, 20, 24)).Children(func() {
		box := ui.Column().Style(s.Width(720), s.MaxWidth(s.Percent(100)), s.Padding(8), s.Gap(4), s.Radius(tk.BorderRadiusLG), s.BorderWidth(1), s.BorderColor(tk.BorderSecondary), s.Background(tk.BgContainer))
		tk.Elevate(box, theme.BoxShadowTertiary)
		box.Children(func() {
			field.TextArea(st.draft, field.TextAreaProps{Variant: field.InputBorderless, MinRows: 2, MaxRows: 6,
				Placeholder: "Message " + st.convs[st.active].name + "…"}).Label("Message")
			ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
				action.ActionIcon(lucide.Paperclip(), action.ActionIconProps{Title: "Attach", Size: theme.Small})
				action.ActionIcon(lucide.Globe(), action.ActionIconProps{Title: "Search the web", Size: theme.Small})
				ui.Spacer()
				send := action.Button("Send", action.ButtonProps{Variant: action.Primary, Size: theme.Small})
				send.Disabled(func() bool { return strings.TrimSpace(st.draft.Get()) == "" }).OnClick(func() { sendDraft(st) })
			})
		})
	})
}

func sendDraft(st *showcase) {
	c := ui.Current()
	cv := &st.convs[st.active]
	cv.messages = append(cv.messages, message{user: true, text: strings.TrimSpace(st.draft.Peek())},
		message{text: replies[st.sent%len(replies)]})
	st.sent++
	st.draft.Set("")
	st.streaming.Set(len(cv.messages) - 1)
	st.start = c.Now()
	st.revision.Set(st.revision.Peek() + 1)
}
