package web

import (
	"math"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

var (
	cssComment  = regexp.MustCompile(`(?s)/\*.*?\*/`)
	property    = regexp.MustCompile(`(--[\w-]+)\s*:\s*([^;]+);`)
	colourValue = regexp.MustCompile(`#[0-9a-fA-F]{3,8}\b|\b(?:rgba?|hsla?|hwb|lab|lch|oklab|oklch|color)\(`)
	primitive   = regexp.MustCompile(`^#[0-9a-f]{6}$`)
	naming      = regexp.MustCompile(`^var\((--[\w-]+)\)$`)
)

// sheet is the stylesheet in the three parts docs/design-system.md lays out.
type sheet struct{ root, dark, rules string }

func readSheet(t *testing.T) sheet {
	t.Helper()
	css := cssComment.ReplaceAllString(newSite(t).get("/assets/site.css").body, "")
	root, rest, ok := block(css, ":root {")
	if !ok {
		t.Fatal("the stylesheet does not open with a :root block")
	}
	media, rules, ok := block(rest, "@media (prefers-color-scheme: dark) {")
	if !ok {
		t.Fatal("no dark block follows :root")
	}
	dark, after, ok := block(media, ":root {")
	if !ok || strings.TrimSpace(after) != "" {
		t.Fatal("the dark block holds something other than one :root")
	}
	return sheet{root, dark, rules}
}

// block returns the body of the block css opens with, and what follows it.
func block(css, opener string) (body, rest string, ok bool) {
	css, ok = strings.CutPrefix(strings.TrimSpace(css), opener)
	if !ok {
		return "", "", false
	}
	depth := 1
	for i, r := range css {
		switch r {
		case '{':
			depth++
		case '}':
			if depth--; depth == 0 {
				return css[:i], css[i+1:], true
			}
		}
	}
	return "", "", false
}

func properties(body string) map[string]string {
	out := map[string]string{}
	for _, m := range property.FindAllStringSubmatch(body, -1) {
		out[m[1]] = strings.TrimSpace(m[2])
	}
	return out
}

// primitives are the properties on :root that hold a colour value.
func primitives(root map[string]string) map[string]string {
	out := map[string]string{}
	for name, value := range root {
		if primitive.MatchString(value) && !strings.HasPrefix(name, "--color-") {
			out[name] = value
		}
	}
	return out
}

// roles resolves each colour role among props to the value of the primitive
// it names.
func roles(t *testing.T, props, prims map[string]string) map[string]string {
	t.Helper()
	out := map[string]string{}
	for name, value := range props {
		if !strings.HasPrefix(name, "--color-") {
			continue
		}
		m := naming.FindStringSubmatch(value)
		if m == nil || prims[m[1]] == "" {
			t.Errorf("%s is %s, not a primitive", name, value)
			continue
		}
		out[name] = prims[m[1]]
	}
	return out
}

func TestLightAndDark(t *testing.T) {
	t.Parallel()
	s := readSheet(t)
	root := properties(s.root)
	prims := primitives(root)
	light := roles(t, root, prims)
	if len(light) == 0 {
		t.Fatal("no colour roles on :root")
	}

	t.Run("Light otherwise", func(t *testing.T) {
		for name, value := range root {
			if colourValue.MatchString(value) && prims[name] == "" {
				t.Errorf("%s writes %s, but only a primitive holds a colour value", name, value)
			}
		}
		outside := property.ReplaceAllString(s.root, "") + s.dark + s.rules
		if m := colourValue.FindString(outside); m != "" {
			t.Errorf("%s is written outside a primitive", m)
		}
	})

	t.Run("Dark preferred", func(t *testing.T) {
		dark := properties(s.dark)
		for name := range light {
			if _, ok := dark[name]; !ok {
				t.Errorf("the dark block does not assign %s", name)
			}
		}
		for name := range dark {
			if _, ok := light[name]; !ok {
				t.Errorf("the dark block assigns %s, which is not a role", name)
			}
		}
		roles(t, dark, prims)
		if rest := strings.TrimSpace(property.ReplaceAllString(s.dark, "")); rest != "" {
			t.Errorf("the dark block holds %q", rest)
		}
		// A rule naming a primitive would keep its light colour in dark.
		for name := range prims {
			if strings.Contains(s.rules, "var("+name+")") {
				t.Errorf("a rule names the primitive %s", name)
			}
		}
	})

	t.Run("Both schemes declared", func(t *testing.T) {
		if !strings.Contains(s.root, "color-scheme: light dark;") {
			t.Error(":root does not set color-scheme: light dark")
		}
		site := newSite(t)
		for _, path := range []string{"/today", "/nowhere"} {
			if body := site.get(path).body; !strings.Contains(body, `<meta name="color-scheme" content="light dark">`) {
				t.Errorf("%s declares no colour schemes:\n%s", path, body)
			}
		}
	})
}

func TestReadableText(t *testing.T) {
	t.Parallel()
	s := readSheet(t)
	root := properties(s.root)
	prims := primitives(root)

	// Muted text is never set on the surface; docs/design-system.md says why.
	pairs := []struct {
		name, fg, bg string
		min          float64
	}{
		{"Text on the surface", "text", "surface", 4.5},
		{"Text on the view", "text", "view", 4.5},
		{"Text on a control", "text", "control", 4.5},
		{"Muted text", "muted", "view", 4.5},
		{"Priority on a control", "muted", "control", 4.5},
		{"Waiting on the view", "waiting", "view", 4.5},
		{"Doing on a control", "doing", "control", 4.5},
		{"Doing on the view", "doing", "view", 4.5},
		{"Alert on the view", "alert", "view", 4.5},
		{"Text on the selected row", "text", "selected", 4.5},
		{"Muted text on the selected row", "muted", "selected", 4.5},
		{"Waiting on the selected row", "waiting", "selected", 4.5},
		{"Doing on the selected row", "doing", "selected", 4.5},
		{"Alert on the selected row", "alert", "selected", 4.5},
		{"Focus on the selected row", "focus", "selected", 3},
		{"Text on the canvas", "text", "canvas", 4.5},
		{"Muted text on the canvas", "muted", "canvas", 4.5},
		{"Text on the accent", "on-accent", "accent", 4.5},
		{"Focus on a link", "focus", "view", 3},
		{"Focus on the menu", "focus", "surface", 3},
	}
	for _, mode := range []struct {
		name  string
		roles map[string]string
	}{
		{"light", roles(t, root, prims)},
		{"dark", roles(t, properties(s.dark), prims)},
	} {
		for _, p := range pairs {
			t.Run(p.name+" in "+mode.name, func(t *testing.T) {
				fg, bg := mode.roles["--color-"+p.fg], mode.roles["--color-"+p.bg]
				if fg == "" || bg == "" {
					t.Fatalf("%s or %s has no colour", p.fg, p.bg)
				}
				if got := contrast(fg, bg); got < p.min {
					t.Errorf("%s on %s is %.2f:1, under %.1f:1", fg, bg, got, p.min)
				}
			})
		}
	}
}

// contrast is the WCAG 2 contrast ratio between two #rrggbb colours.
func contrast(a, b string) float64 {
	la, lb := luminance(a), luminance(b)
	return (max(la, lb) + 0.05) / (min(la, lb) + 0.05)
}

func luminance(hex string) float64 {
	var l float64
	for i, weight := range []float64{0.2126, 0.7152, 0.0722} {
		v, _ := strconv.ParseUint(hex[1+2*i:3+2*i], 16, 8)
		c := float64(v) / 255
		if c <= 0.04045 {
			c /= 12.92
		} else {
			c = math.Pow((c+0.055)/1.055, 2.4)
		}
		l += weight * c
	}
	return l
}
