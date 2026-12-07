package form

import (
	"context"
	"reflect"
	"slices"
	"time"

	"github.com/JerichoDing/cogo/pkg/display"
	"github.com/JerichoDing/cogo/pkg/internal/l10n"
	"github.com/JerichoDing/cogo/pkg/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type Variant int

const (
	Borderless Variant = iota
	Filled
	Outlined
)

type Layout int

const (
	// LayoutAuto takes the form's layout, which is Horizontal by default.
	LayoutAuto Layout = iota
	Horizontal
	Vertical
)

// Host is a *Form of any value type, as Group, Field and SubmitFooter take it.
type Host interface{ formHost() *host }

type Props[T any] struct {
	// Variant picks the groups' look: Borderless titles them over a line, Filled and Outlined box
	// them in cards that collapse.
	Variant Variant
	// Layout puts labels beside their controls (Horizontal) or above them (Vertical).
	Layout Layout
	// ItemMinWidth is the least width of a control beside its label; ItemMinWidthPercent, as a
	// percent of the field's row, raises it on wide rows, as Cogo's max(34%, 240px).
	ItemMinWidth        float32
	ItemMinWidthPercent float32
	// Gap spaces the groups: 16 DIPs, or 48 when Borderless, when zero.
	Gap float32
	// ValidateOn is when fields check their values; ValidateAuto by default.
	ValidateOn ValidateOn
	// OnSubmit gets the values once every field is valid. The values become the form's baseline
	// unless it returns an error.
	OnSubmit func(values T) error
	// OnValuesChange gets the values after a change, ChangeDebounce after the last one, as to
	// save as the user types.
	OnValuesChange func(values T)
	ChangeDebounce time.Duration
}

// View lays out the groups and fields content builds for f, and runs f's checks and submission.
func View[T any](f *Form[T], p Props[T], content func()) ui.Element {
	c := ui.Current()
	h := &f.host
	mounted := true
	h.wake = func() {
		c.Post(func() {
			if mounted {
				h.drain()
				h.finish()
				h.refresh()
			}
		})
	}
	ui.OnCleanup(func() {
		mounted = false
		if h.cancelChange != nil {
			h.cancelChange()
		}
		for _, fs := range h.fields {
			if fs.cancel != nil {
				fs.cancel()
			}
		}
	})
	layout := p.Layout
	if layout == LayoutAuto {
		layout = Horizontal
	}
	h.view = viewSettings{variant: p.Variant, layout: layout, itemMinWidth: p.ItemMinWidth, itemMinWidthPercent: p.ItemMinWidthPercent, validateOn: p.ValidateOn}
	h.groupFields = 0
	h.dirty, h.reset = f.IsDirty, f.Reset
	h.finish = func() {
		if !h.submitting || h.busy() {
			return
		}
		h.submitting = false
		if !h.hasErrors() && p.OnSubmit != nil && p.OnSubmit(deepCopy(f.Values)) == nil {
			f.baseline = deepCopy(f.Values)
			for _, fs := range h.fields {
				fs.touched, fs.edited = false, false
			}
			h.submitCount = 0
		}
	}
	h.submit = func() {
		h.validateAll()
		h.submitting = true
		h.finish()
		h.refresh()
	}
	h.valuesChanged = func() {
		if p.OnValuesChange == nil {
			return
		}
		if h.cancelChange != nil {
			h.cancelChange()
		}
		notify := func() { p.OnValuesChange(deepCopy(f.Values)) }
		if p.ChangeDebounce > 0 {
			h.cancelChange = c.After(p.ChangeDebounce, notify)
		} else {
			notify()
		}
	}
	gap := p.Gap
	switch {
	case gap > 0:
	case p.Variant == Borderless:
		gap = 48
	default:
		gap = 16
	}
	root := ui.Column().Style(s.Gap(gap), s.AlignSelf(s.Stretch))
	root.Children(content)

	return root
}

type FieldProps struct {
	// Name keys the field's state; a field without one only lays out its label and control.
	Name string
	// Label and Desc show beside the control, or above it in a vertical layout; Tag adds a small
	// tag after the label.
	Label, Desc, Tag string
	// Value is a signal, a func() any reading a reactive value, or a fixed value used by validation.
	Value any
	// Required errs while Value is empty: "", nil, or an empty slice or map. RequiredText
	// replaces "This field is required".
	Required     bool
	RequiredText string
	// Validate returns the field's error, or "" when it is valid.
	Validate func() string
	// ValidateAsync checks the value off the UI thread once Validate passes, ValidateDebounce
	// after it changes; its context ends when a newer check starts.
	ValidateAsync    func(ctx context.Context, value any) string
	ValidateDebounce time.Duration
	// ValidateOn overrides the form's for this field.
	ValidateOn ValidateOn
	// Deps names fields whose changes check this one again once it was touched.
	Deps []string
	// Layout overrides the form's for this field.
	Layout Layout
	// MinWidth is the least width of the control beside its label.
	MinWidth float32
}

// Field lays out a control built by control with its label, description and error, and keeps the
// state of the field named p.Name: touched, edited, its error and its checks.
func Field(f Host, p FieldProps, control func()) ui.Element {
	tk := theme.SurfaceTokens()
	h := f.formHost()
	layout := p.Layout
	if layout == LayoutAuto {
		layout = h.view.layout
	}
	if h.groupFields > 0 {
		line := tk.BorderSecondary.Alpha(0.66)
		if h.view.variant == Borderless {
			line = line.Alpha(0)
		}
		ui.Box().Key("divider-"+p.Name).Style(s.Height(1), s.AlignSelf(s.Stretch), s.Background(line))
	}
	h.groupFields++

	var root ui.Element
	if layout == Vertical {
		root = ui.Column().Key(p.Name).Style(s.Gap(8), s.Align(s.Stretch))
	} else {
		root = ui.Row().Key(p.Name).Style(s.Gap(12), s.Align(s.Center), s.Justify(s.SpaceBetween))
	}
	root.Style(s.PaddingY(16), s.AlignSelf(s.Stretch))
	root.Children(func() {
		if p.Label != "" || p.Desc != "" {
			title := fieldTitle(tk, p)
			if layout == Horizontal {
				title.Style(s.Grow(1), s.Basis(0), s.MinWidth(0))
			}
		}
		col := ui.Column().Style(s.Gap(4))
		if layout == Vertical {
			col.Style(s.Align(s.Stretch), s.AlignSelf(s.Stretch))
		} else {
			col.Style(s.Align(s.End), s.NoShrink(true))
			if p.MinWidth > 0 {
				col.Style(s.MinWidth(p.MinWidth))
			} else {
				size := root.Size()
				col.Style(s.Dynamic(func() s.Attr {
					return s.MinWidth(max(h.view.itemMinWidth, size.Get().Width*h.view.itemMinWidthPercent/100))
				}))
			}
		}
		var fs *fieldState
		if p.Name != "" {
			if p.RequiredText == "" {
				p.RequiredText = l10n.Text("formRequired")
			}
			var read func() any
			switch src := p.Value.(type) {
			case interface{ Any() any }:
				read = src.Any
			case func() any:
				read = src
			default:
				read = func() any { return src }
			}
			fs = h.field(p.Name)
			fs.read = read
			type observation struct {
				value any
				focus bool
			}
			ui.WatchFunc(func() observation {
				return observation{read(), col.FocusWithin()}
			}, func(now, prev observation) {
				props := p
				props.Value = now.value
				h.observe(p.Name, props, now.focus)
			}, func(a, b observation) bool { return reflect.DeepEqual(a, b) })
			ui.OnCleanup(func() {
				if h.fields[p.Name] == fs {
					if fs.cancel != nil {
						fs.cancel()
					}
					delete(h.fields, p.Name)
					h.order = slices.DeleteFunc(h.order, func(n string) bool { return n == p.Name })
				}
			})
		}
		col.Children(func() {
			control()
			if fs == nil {
				return
			}
			ui.Dynamic(func() {
				if err := h.Error(p.Name); err != "" {
					ui.Text(err).Style(s.FontSize(12), s.TextColor(tk.Error))
				}
			})
		})
	})
	return root
}

func fieldTitle(tk *theme.Tokens, p FieldProps) ui.Element {
	return ui.Column().Style(s.Gap(8)).Children(func() {
		if p.Label != "" {
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.Text(p.Label).Style(s.FontSize(14), s.FontWeight(500), s.TextColor(tk.Text))
				if p.Required {
					ui.Text("*").Style(s.FontSize(14), s.TextColor(tk.Error))
				}
				if p.Tag != "" {
					display.Tag(p.Tag, display.TagProps{Size: theme.Middle})
				}
			})
		}
		if p.Desc != "" {
			ui.Text(p.Desc).Style(s.FontSize(12), s.LineHeight(1.44), s.TextColor(tk.TextDescription))
		}
	})
}
