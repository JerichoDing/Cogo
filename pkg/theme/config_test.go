package theme

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func brand() *Config {
	light, dark := *Light(), *Dark()
	light.Primary, light.PrimaryHover, light.PrimaryActive = s.Hex("#0559ff"), s.Hex("#044ee0"), s.Hex("#0343c2")
	dark.Primary, dark.PrimaryHover, dark.PrimaryActive = s.Hex("#1e61e6"), s.Hex("#1c5ad6"), s.Hex("#174bb3")
	light.PrimaryForeground, dark.PrimaryForeground = light.TextLightSolid, dark.TextLightSolid
	return NewConfig(light, dark)
}

func TestDefaultTokensKeepCogoPrimaryForeground(t *testing.T) {
	for _, tk := range []*Tokens{Light(), Dark()} {
		if tk.PrimaryForeground != tk.BgLayout {
			t.Errorf("dark=%v PrimaryForeground = %+v, want BgLayout %+v", tk.Dark, tk.PrimaryForeground, tk.BgLayout)
		}
	}
}

func TestConfigTokensFollowAppearance(t *testing.T) {
	cfg := brand()
	var got *Tokens
	tt := ui.NewTester(func() {
		cfg.Apply()
		ui.Effect(func() { got = TokensOf() })
	}, 100, 100)
	if got.Dark || got.Primary != s.Hex("#0559ff") || got.PrimaryForeground != got.TextLightSolid {
		t.Errorf("light tokens = Dark %v Primary %+v PrimaryForeground %+v", got.Dark, got.Primary, got.PrimaryForeground)
	}
	tt.SetDark(true)
	if !got.Dark || got.Primary != s.Hex("#1e61e6") {
		t.Errorf("dark tokens = Dark %v Primary %+v", got.Dark, got.Primary)
	}
}

func TestConfigSetsTheWindowTheme(t *testing.T) {
	cfg := brand()
	var accent, text s.Color
	ui.NewTester(func() {
		cfg.Apply()
		accent, text = ui.Current().Theme().Accent, ui.Current().Theme().AccentText
	}, 100, 100)
	if accent != s.Hex("#0559ff") || text != Light().TextLightSolid {
		t.Errorf("theme accent %+v on %+v, want brand primary under TextLightSolid", accent, text)
	}
}

func TestTokensOfFollowsAThemedSubtree(t *testing.T) {
	cfg := brand()
	var outside, inside *Tokens
	ui.NewTester(func() {
		Apply()
		outside = TokensOf()
		ui.Themed(cfg.Theme(true)).Children(func() {
			inside = TokensOf()
			light, dark := AppearanceTokens()
			if light.Primary != cfg.light.Primary || dark.Primary != cfg.dark.Primary {
				t.Error("subtree lost its custom palette pair")
			}
		})
	}, 100, 100)
	if outside.Primary != Light().Primary {
		t.Errorf("outside Primary = %+v, want Cogo's %+v", outside.Primary, Light().Primary)
	}
	if !inside.Dark || inside.Primary != s.Hex("#1e61e6") {
		t.Errorf("inside = Dark %v Primary %+v, want the brand's dark tokens", inside.Dark, inside.Primary)
	}
}

func TestTokensOfAnotherThemeUsesCogoDefaults(t *testing.T) {
	var got *Tokens
	ui.NewTester(func() {
		c := ui.Current()
		c.SetTheme(ui.DarkTheme())
		ui.Effect(func() { got = TokensOf() })
	}, 100, 100)
	if *got != *Dark() {
		t.Error("a theme no Config made should take Cogo's dark tokens")
	}
}

func TestConfigTokensAreCopies(t *testing.T) {
	cfg := brand()
	cfg.Tokens(false).Primary = s.Hex("#ff0000")
	if cfg.Tokens(false).Primary != s.Hex("#0559ff") {
		t.Error("changing returned tokens changed the Config")
	}
	if NewConfig(*Dark(), *Dark()).Tokens(false).Dark {
		t.Error("NewConfig should mark the light set as light")
	}
}

func TestSurfaceTokensRetainConfiguredColors(t *testing.T) {
	light, dark := *Light(), *Dark()
	light.BgElevated, dark.BgElevated = s.Hex("#def0ff"), s.Hex("#192938")
	light.Primary, dark.Primary = s.Hex("#244690"), s.Hex("#90b0ff")
	cfg := NewConfig(light, dark)
	var tk *Tokens
	tt := ui.NewTester(func() { cfg.Apply(); tk = SurfaceTokens() }, 200, 100)
	for _, dark := range []bool{false, true, false} {
		tt.SetDark(dark)
		tt.Frame()
		th, want := cfg.Theme(dark), cfg.Tokens(dark)
		if got := th.Resolve(tk.BgElevated); got != want.BgElevated {
			t.Errorf("dark=%v: elevated %+v, want %+v", dark, got, want.BgElevated)
		}
		if got := th.Resolve(tk.Primary); got != want.Primary {
			t.Errorf("dark=%v: primary %+v, want %+v", dark, got, want.Primary)
		}
	}
}
