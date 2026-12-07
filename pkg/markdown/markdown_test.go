package markdown

import (
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/JerichoDing/cogo/pkg/internal/testkit"
	"github.com/JerichoDing/cogo/pkg/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func near(a, b float32) bool { return a-b < 0.01 && b-a < 0.01 }

func TestThemeDefaultVariant(t *testing.T) {
	tk := theme.Light()
	th := themeFor(tk, MarkdownProps{})
	if th.FontSize != 16 || th.LineHeight != 1.8 || !near(th.BlockSpacing, 1) || !near(th.ItemSpacing, 0.66) {
		t.Errorf("size %v, line %v, blocks %v, items %v", th.FontSize, th.LineHeight, th.BlockSpacing, th.ItemSpacing)
	}
	sizes := [6]float32{2.5, 2, 1.5, 1.25, 1, 1}
	tops := [6]float32{2, 1.6, 1.2, 1, 1, 1}
	for i, h := range th.Headings {
		if !near(h.Size, sizes[i]) || !near(h.Top, tops[i]) || !near(h.Bottom, tops[i]) || h.Weight != 700 {
			t.Errorf("h%d %+v, want size %v and room %v", i+1, h, sizes[i], tops[i])
		}
	}
	if th.Link != tk.InfoText || th.QuoteText != tk.TextSecondary || th.QuoteBar != tk.Border || th.QuoteBarWidth != 4 {
		t.Errorf("link %+v, quote %+v/%+v/%v", th.Link, th.QuoteText, th.QuoteBar, th.QuoteBarWidth)
	}
	if th.CodeBackground != tk.FillSecondary || th.TableBorder != tk.BorderSecondary || th.TableHeader != tk.FillQuaternary ||
		th.TableCellPadding != [2]float32{1, 0.75} {
		t.Errorf("code %+v, table %+v/%+v/%v", th.CodeBackground, th.TableBorder, th.TableHeader, th.TableCellPadding)
	}
	if th.Alerts != [5]style.Color{tk.Info, tk.Success, tk.Purple, tk.Warning, tk.Error} {
		t.Errorf("alerts %+v", th.Alerts)
	}
}

func TestThemeChatVariantAndOverrides(t *testing.T) {
	tk := theme.Dark()
	th := themeFor(tk, MarkdownProps{Variant: Chat})
	if th.FontSize != 14 || th.LineHeight != 1.6 || !near(th.BlockSpacing, 0.5) {
		t.Errorf("size %v, line %v, blocks %v", th.FontSize, th.LineHeight, th.BlockSpacing)
	}
	if h := th.Headings[0]; !near(h.Size, 1.375) || !near(h.Top, 1) {
		t.Errorf("h1 %+v", h)
	}
	th = themeFor(tk, MarkdownProps{Variant: Chat, FontSize: 18, LineHeight: 2, MarginMultiple: 3, HeaderMultiple: 1})
	if th.FontSize != 18 || th.LineHeight != 2 || !near(th.BlockSpacing, 1.5) || !near(th.Headings[1].Size, 2) {
		t.Errorf("overrides: size %v, line %v, blocks %v, h2 %v", th.FontSize, th.LineHeight, th.BlockSpacing, th.Headings[1].Size)
	}
}

const doc = "# Title\n\nSome **bold** text and a [link](https://github.com/JerichoDing/cogo).\n\n" +
	"```go\npackage main\n\nfunc main() {}\n```\n\n```sh\ngo test ./...\n```\n"

func mdTester(src string, p MarkdownProps) *ui.Tester {
	return ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(style.Padding(20)).Children(func() {
			Markdown(src, p)
		})
	}, 600, 600)
}

func TestMarkdownRendersWithCogoCodeBlocks(t *testing.T) {
	tt := mdTester(doc, MarkdownProps{})
	for _, s := range []string{"Title", "Some", "bold"} {
		if !tt.HasText(s) {
			t.Errorf("texts %q, want %q", tt.Texts(), s)
		}
	}
	block, ok := tt.AccessByRole(ui.RoleGroup, "Code, Go")
	if !ok {
		t.Fatal("the go block is not a Highlighter")
	}
	if block.Bounds.H <= 38 {
		t.Errorf("go block %+v, want a multi-line Highlighter", block.Bounds)
	}
	line, ok := tt.AccessByRole(ui.RoleGroup, "Code, Shell")
	if !ok || line.Bounds.H != 38 {
		t.Errorf("sh block %+v (found %v), want a 38-high Snippet", line.Bounds, ok)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Copy code"); ok {
		t.Error("mygo's default code block still shows")
	}
}

func TestMarkdownFullFeaturedCodeBlocks(t *testing.T) {
	tt := mdTester(doc, MarkdownProps{FullFeaturedCodeBlock: true})
	if _, ok := tt.AccessByRole(ui.RoleButton, "Collapse"); !ok {
		t.Error("no full-featured header")
	}
	if _, ok := tt.AccessByRole(ui.RoleGroup, "Code, Shell"); !ok {
		t.Fatal("no sh block")
	}
	if info, _ := tt.AccessByRole(ui.RoleGroup, "Code, Shell"); info.Bounds.H == 38 {
		t.Error("a full-featured Markdown still shows a one-line block as a Snippet")
	}
}

func TestMarkdownLongSingleLineIsAHighlighter(t *testing.T) {
	tt := mdTester("```sh\necho this line is longer than thirty-two characters\n```\n", MarkdownProps{})
	if info, ok := tt.AccessByRole(ui.RoleGroup, "Code, Shell"); !ok || info.Bounds.H == 38 {
		t.Errorf("block %+v (found %v), want a Highlighter", info.Bounds, ok)
	}
}

func TestMarkdownChatIsSmaller(t *testing.T) {
	heading := func(p MarkdownProps) float32 {
		tt := mdTester("# Title\n\nText", p)
		info, ok := tt.AccessByRole(ui.RoleHeading, "Title")
		if !ok {
			t.Fatal("no heading")
		}
		return info.Bounds.H
	}
	if chat, def := heading(MarkdownProps{Variant: Chat}), heading(MarkdownProps{}); chat >= def*0.7 {
		t.Errorf("chat heading %v tall, default %v", chat, def)
	}
}

func TestMarkdownOnLink(t *testing.T) {
	var got string
	tt := mdTester("[Cogo](https://github.com/JerichoDing/cogo)", MarkdownProps{OnLink: func(url string) { got = url }})
	info, ok := tt.AccessByRole(ui.RoleLink, "Cogo")
	if !ok {
		t.Fatal("no link")
	}
	tt.ClickAt(ui.Point{X: info.Bounds.X + 5, Y: info.Bounds.Y + info.Bounds.H/2})
	tt.Advance(time.Second)
	tt.Frame()
	if got != "https://github.com/JerichoDing/cogo" {
		t.Errorf("OnLink got %q", got)
	}
}

func TestMarkdownCodeFollowsTextSize(t *testing.T) {
	block := func(p MarkdownProps) float32 {
		tt := mdTester("```go\na\nb\nc\nd\n```\n", p)
		info, ok := tt.AccessByRole(ui.RoleGroup, "Code, Go")
		if !ok {
			t.Fatal("no code block")
		}
		return info.Bounds.H
	}
	if small, big := block(MarkdownProps{FontSize: 12}), block(MarkdownProps{FontSize: 28}); big < small+40 {
		t.Errorf("code block %v tall at 28 DIP text, %v at 12", big, small)
	}
}

func TestMarkdownThemeFollowsPropsChanges(t *testing.T) {
	variant := ui.NewSignal(Default)
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(style.Padding(20)).Children(func() {
			ui.DynamicOn(variant.Get, func(v Variant) { Markdown("# Title\n\nText", MarkdownProps{Variant: v}) })
		})
	}, 600, 600)
	h := func() float32 {
		info, _ := tt.AccessByRole(ui.RoleHeading, "Title")
		return info.Bounds.H
	}
	before := h()
	variant.Set(Chat)
	tt.Frame()
	if after := h(); after >= before*0.7 {
		t.Errorf("heading %v tall after switching to Chat, %v before", after, before)
	}
}

func TestMarkdownLoadsImages(t *testing.T) {
	var mu sync.Mutex
	var asked []string
	load := func(url string) (ui.ImageSource, error) {
		mu.Lock()
		asked = append(asked, url)
		mu.Unlock()
		return nil, errors.New("offline")
	}
	tt := mdTester("![cat](https://example.com/cat.png)", MarkdownProps{LoadImage: load})
	for range 100 {
		tt.Frame()
		mu.Lock()
		n := len(asked)
		mu.Unlock()
		if n > 0 {
			break
		}
		time.Sleep(2 * time.Millisecond)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(asked) == 0 || asked[0] != "https://example.com/cat.png" {
		t.Errorf("LoadImage asked for %q", asked)
	}
}

func TestMountedMarkdownFollowsAppearanceWithoutReopeningCode(t *testing.T) {
	light, dark := *theme.Light(), *theme.Dark()
	light.FillQuaternary, dark.FillQuaternary = style.Hex("#eeeeef"), style.Hex("#28292a")
	cfg := theme.NewConfig(light, dark)
	source := ui.NewSignal("## Heading\n\n```go\npackage main\n```")
	tt := ui.NewTester(func() {
		cfg.Apply()
		Markdown(source, MarkdownProps{FullFeaturedCodeBlock: true})
	}, 480, 300)
	header, ok := tt.AccessByRole(ui.RoleButton, "Collapse")
	if !ok {
		t.Fatal("missing code disclosure")
	}
	tt.ClickAt(ui.Point{X: header.Bounds.X + 4, Y: header.Bounds.Y + 4})
	tt.Advance(time.Second)
	check := func(tokens *theme.Tokens) {
		t.Helper()
		heading, _ := tt.AccessByRole(ui.RoleHeading, "Heading")
		if ink := testkit.Ink(tt, 480, heading.Bounds, tokens.BgLayout); !testkit.Near(ink, tokens.Text) {
			t.Errorf("heading ink %+v, want %+v", ink, tokens.Text)
		}
		block, _ := tt.AccessByRole(ui.RoleGroup, "Code, Go")
		if fill := testkit.PixelAt(tt, 480, block.Bounds.X+block.Bounds.W/2, block.Bounds.Y+2); !testkit.Near(fill, tokens.FillQuaternary) {
			t.Errorf("code block fill %+v, want %+v", fill, tokens.FillQuaternary)
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, "Expand"); !ok {
			t.Error("code block lost its collapsed state")
		}
	}
	check(&light)
	tt.SetDark(true)
	check(&dark)
	source.Set(source.Peek() + "\n\nNew paragraph")
	tt.Frame()
	if !tt.HasText("New paragraph") {
		t.Error("document stopped following its source after appearance changed")
	}
}
