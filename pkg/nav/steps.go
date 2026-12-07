package nav

import (
	"strconv"

	"github.com/JerichoDing/cogo/pkg/lucide"
	"github.com/JerichoDing/cogo/pkg/theme"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type StepStatus int

const (
	StepAuto StepStatus = iota
	StepWait
	StepProcess
	StepFinish
	StepError
)

type StepItem struct {
	// Title and Description are what the step says.
	Title, Description string
	// Icon replaces the step's number or check.
	Icon *ui.SVG
	// Status overrides the status Current gives the step.
	Status StepStatus
}

type StepsProps struct {
	// Items are the steps, in order.
	Items []StepItem
	// Current is the index of the step in process: the ones before it are finished and the ones
	// after wait. Negative leaves every step without a status, in a neutral look.
	Current int
	// Vertical stacks the steps with the connector running down beside them.
	Vertical bool
	// Dot shows a small dot for each step instead of a numbered circle.
	Dot bool
}

const stepGuide StepStatus = -1

func stepStatus(i, current int, it StepItem) StepStatus {
	switch {
	case it.Status != StepAuto:
		return it.Status
	case current < 0:
		return stepGuide
	case i < current:
		return StepFinish
	case i == current:
		return StepProcess
	}
	return StepWait
}

// Steps shows the steps of a process, numbered circles linked by connectors that turn primary
// after the steps finished.
func Steps(p StepsProps) ui.Element {
	tk := theme.SurfaceTokens()
	var root ui.Element
	if p.Vertical {
		root = ui.Column().Style(sty.AlignSelf(sty.Stretch))
	} else {
		root = ui.Row().Style(sty.Gap(8), sty.Align(sty.Center), sty.AlignSelf(sty.Stretch))
	}
	root.Children(func() {
		for i, it := range p.Items {
			status := stepStatus(i, p.Current, it)
			last := i == len(p.Items)-1
			item := ui.Row().Style(sty.Gap(8), sty.Align(sty.Center), sty.MinWidth(0))
			if p.Vertical {
				item.Style(sty.Gap(12), sty.Align(sty.Start))
				if !last {
					item.Style(sty.Padding(0, 0, 18, 0))
				}
			} else if !last {
				item.Style(sty.Grow(1))
			}
			item.Children(func() {
				stepIndicator(tk, i, it, status, p.Dot)
				if it.Title != "" || it.Description != "" {
					body := ui.Column().Style(sty.Gap(2), sty.MinWidth(0))
					if p.Vertical {
						body.Style(sty.Grow(1))
					}
					body.Children(func() {
						if it.Title != "" {
							title := ui.Text(it.Title).Style(sty.FontSize(14), sty.LineHeight(22.0/14))
							switch status {
							case StepError:
								title.Style(sty.TextColor(tk.Error))
							case StepWait:
								title.Style(sty.TextColor(tk.TextDescription))
							case StepProcess:
								title.Style(sty.TextColor(tk.Text), sty.FontWeight(500))
							default:
								title.Style(sty.TextColor(tk.Text))
							}
							if !p.Vertical {
								title.Style(sty.SingleLine(true))
							}
						}
						if it.Description != "" {
							ui.Text(it.Description).Style(sty.FontSize(13), sty.LineHeight(1.5), sty.TextColor(tk.TextSecondary))
						}
					})
				}
				if !last {
					line := tk.BorderSecondary
					if status == StepFinish {
						line = tk.Primary
					}

					conn := ui.Box().Style(sty.Background(line))
					switch {
					case p.Vertical && p.Dot:
						conn.Style(sty.Position(sty.Absolute), sty.Top(20), sty.Bottom(4), sty.Left(3), sty.Width(1))
					case p.Vertical:
						conn.Style(sty.Position(sty.Absolute), sty.Top(26), sty.Bottom(4), sty.Left(11), sty.Width(1))
					default:
						conn.Style(sty.Height(1), sty.Grow(1), sty.MinWidth(16))
					}
				}
			})
		}
	})
	return root
}

func stepIndicator(tk *theme.Tokens, i int, it StepItem, status StepStatus, dot bool) {
	if dot {
		bg := tk.TextQuaternary
		if status == StepProcess || status == StepFinish {
			bg = tk.Primary
		}

		ui.Box().Style(
			sty.Width(7), sty.Height(7), sty.Radius(3.5), sty.NoShrink(true), sty.Background(bg),
			sty.Margin(8, 0, 0, 0),
		)
		return
	}
	border, fg := tk.Border, tk.TextDescription
	ind := ui.Row().Style(
		sty.Width(22), sty.Height(22), sty.Radius(11), sty.NoShrink(true), sty.Justify(sty.Center),
		sty.Align(sty.Center), sty.FontSize(12), sty.FontWeight(500),
	)
	switch status {
	case StepError:
		border, fg = tk.Error, tk.Error
	case StepFinish:
		border, fg = tk.Primary, tk.Primary
	case StepProcess:
		border, fg = tk.Primary, tk.PrimaryForeground

		ind.Style(sty.Background(tk.Primary))
	case stepGuide:
		fg = tk.TextSecondary
	}

	ind.Style(sty.BorderWidth(1), sty.BorderColor(border), sty.TextColor(fg)).Children(func() {
		switch {
		case it.Icon != nil:
			ui.Icon(it.Icon).Style(sty.FontSize(12))
		case status == StepFinish:
			ui.Icon(lucide.Check()).Style(sty.FontSize(12))
		default:
			ui.Text(strconv.Itoa(i + 1)).Style(sty.FontFeatures("tnum"))
		}
	})
}
