package main

import (
	"encoding/base64"
	"encoding/json"
	ico "github.com/biessek/golang-ico"
	"image"
	"image/color"
	"os"
	"strings"
	"testing"
)

func TestParseThemeColor(t *testing.T) {
	for value, want := range map[string]color.NRGBA{
		"#e0f3ff": {R: 0xe0, G: 0xf3, B: 0xff, A: 255},
		"#f0a":    {R: 0xff, G: 0x00, B: 0xaa, A: 255},
		"#000000": {R: 0, G: 0, B: 0, A: 255},
	} {
		got, err := parseThemeColor(value)
		if err != nil {
			t.Errorf("%q: %v", value, err)
			continue
		}
		if got != want {
			t.Errorf("%q: parsed to %+v, expected %+v", value, got, want)
		}
	}

	for _, value := range []string{"", "not a color", "#12345", "rgb(1,2,3)"} {
		if _, err := parseThemeColor(value); err == nil {
			t.Errorf("%q must be rejected", value)
		}
	}
}

// The values are what the generated PWA icons are painted with, so changing the
// conversion maths has to be a deliberate decision.
func TestGetContrastColor(t *testing.T) {
	for theme, want := range map[string]string{
		"#e0f3ff": "#00111e",
		"#ffffff": "#0f0f0f",
		"#000000": "#efefef",
		"#aabbcc": "#0c0f14",
		"#123456": "#e5eff9",
		"#808080": "#efefef",
	} {
		if got := getContrastColor(theme); got != want {
			t.Errorf("theme %q: got %q, expected %q", theme, got, want)
		}
	}
}

// The base64 override of customization.logo.
func TestLogoSvg(t *testing.T) {
	for _, override := range []string{
		base64.StdEncoding.EncodeToString([]byte("<svg/>")),
		// the wrapping a terminal or a YAML block scalar produces
		base64.StdEncoding.EncodeToString([]byte("<svg/>")) + "\n",
	} {
		svg, err := logoSvg(override)
		if err != nil || svg != "<svg/>" {
			t.Errorf("%q: got %q, %v", override, svg, err)
		}
	}

	if svg, err := logoSvg(""); svg != "" || err != nil {
		t.Errorf("empty override means 'not set': got %q, %v", svg, err)
	}

	for _, override := range []string{
		base64.StdEncoding.EncodeToString([]byte("<html/>")), // no SVG document
		"####", // not base64
	} {
		if _, err := logoSvg(override); err == nil {
			t.Errorf("%q must be refused", override)
		}
	}
}

// Which logo the PWA icons are generated from: nothing configured, or an overriding
// one. The shipped SVGs have to be repainted by the icon generation, so their fill
// color is checked along the way.
func TestLogoSvgs(t *testing.T) {
	b64 := func(svg string) string { return base64.StdEncoding.EncodeToString([]byte(svg)) }
	config.Customization.Colors.Theme = "#e0f3ff"

	mainLogo, smallLogo := logoSvgs(Customization{})
	for _, svg := range []string{mainLogo, smallLogo} {
		if !strings.Contains(svg, `fill="#000000"`) {
			t.Errorf("shipped logo is not painted with %s, the icons would stay uncolored", "#000000")
		}
	}
	if mainLogo == smallLogo {
		t.Error("logo.svg and logo_small.svg must be different files")
	}
	// the PWA icons of the shipped logo get the same margin an overriding logo gets,
	// so that the round crop of Android does not cut its edges; the favicons, which
	// Android crops never, keep the logo at the size it always had
	if mainLogo != shrinkLogoSvg(readSvgFile(sourceLogoPath)) {
		t.Error("the PWA icons of the shipped logo have to be reduced like an overriding one")
	}
	if smallLogo != readSvgFile(sourceSmallLogoPath) {
		t.Error("the source of the favicons must keep the size the shipped small logo has")
	}

	override := `<svg viewBox="0 0 100 100"><path fill="#000000" d="M10 10h80v80h-80z"/></svg>`
	mainLogo, smallLogo = logoSvgs(Customization{Logo: b64(override)})
	if mainLogo != shrinkLogoSvg(override) || smallLogo != shrinkLogoSvg(override) {
		t.Errorf("favicons have to be generated from an overriding logo: %q, %q", mainLogo, smallLogo)
	}
}

// A logo made of what the rasterizer does not draw - SVG text above all - would give
// icons of nothing but the theme color, so it does not reach the icons.
func TestLogoSvgsRefusesWhatIsNotDrawn(t *testing.T) {
	b64 := func(svg string) string { return base64.StdEncoding.EncodeToString([]byte(svg)) }
	config.Customization.Colors.Theme = "#e0f3ff"

	text := `<svg viewBox="0 0 100 100"><text x="10" y="50" font-size="30" fill="#000000">LO</text></svg>`
	if ink := drawnPixels(shrinkLogoSvg(text), logoProbeSide); ink >= minLogoInk {
		t.Fatalf("SVG text is expected not to be drawn, got %d pixels of ink", ink)
	}

	mainLogo, smallLogo := logoSvgs(Customization{Logo: b64(text)})
	if mainLogo == shrinkLogoSvg(text) {
		t.Error("a logo which paints nothing must not become the PWA icon")
	}
	for _, svg := range []string{mainLogo, smallLogo} {
		if !strings.Contains(svg, `fill="#000000"`) {
			t.Error("the icons fall back to the logo of CasaVue, which has to be repainted")
		}
	}
}

// An own logo painted with pure black has to get the color the header paints its title
// with, like the logo of CasaVue does: #000 and #000000, in fill, stroke or a gradient
// stop, and nothing which only looks nearly black.
func TestRecolorLogo(t *testing.T) {
	for _, svg := range []string{
		`<path fill="#000000"/>`,
		`<path fill="#000"/>`,
		`<path fill='#000'/>`,
		`<path FILL = "#000000"/>`,
		`<g stroke="#000"><stop stop-color="#000000"/></g>`,
		// the same black of an export from Inkscape or Illustrator: in a style attribute
		`<path style="font-size:31.9px;line-height:125%;fill:#000000;stroke:#000;stroke-width:0.26px;fill-opacity:1"/>`,
		// or in a <style> block, where a class of its own carries the color
		`<style>.st0{fill:#000;stroke:#000000}</style>`,
	} {
		got := recolorLogo(svg, "#efefef")
		if !strings.Contains(got, "#efefef") || strings.Contains(got, "#000") {
			t.Errorf("%s: got %s", svg, got)
		}
	}

	for _, svg := range []string{
		`<path fill="#050505"/>`,              // nearly black stays
		`<path fill="#0000ff"/>`,              // not black at all
		`<path fill="black"/>`,                // nor the named color
		`<rect x="#000"/>`,                    // not a color of the logo
		`<path style="stroke-width:0.26px"/>`, // a style attribute without a color
		`<path style="fill:#0000ff"/>`,        // a color of its own in a style attribute
	} {
		if got := recolorLogo(svg, "#efefef"); got != svg {
			t.Errorf("%s has to stay as it is, got %s", svg, got)
		}
	}
}

// The rendered favicon and the PWA icons are rounded squares of the theme color like
// favicon.svg is, and not the whole square canvas they are drawn on.
func TestRenderedIconsAreRoundedSquares(t *testing.T) {
	originalTheme, originalIcons, originalFavicon := config.Customization.Colors.Theme, pwaIconsFolderPath, faviconPath
	defer func() {
		config.Customization.Colors.Theme, pwaIconsFolderPath, faviconPath = originalTheme, originalIcons, originalFavicon
	}()
	config.Customization.Colors.Theme = "#deaded"
	dir := t.TempDir()
	pwaIconsFolderPath, faviconPath = dir, dir+"/favicon.ico"

	if err := convertSvgToFavicons(`<svg viewBox="0 0 100 100"><path fill="#000" d="M10 10h80v80h-80z"/></svg>`); err != nil {
		t.Fatal(err)
	}
	file, err := os.Open(faviconPath)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	favicon, err := ico.Decode(file)
	if err != nil {
		t.Fatal(err)
	}
	assertRoundedSquare(t, "favicon.ico", favicon)

	// the radius of the background is a percentage, so that an own logo with a viewBox
	// of its own gets the same rounding and not one of its own units
	if svg := readStringFile(pwaIconsFolderPath + "/favicon.svg"); !strings.Contains(svg, `rx="12.5%"`) {
		t.Errorf("the background of favicon.svg has to be a rounded square, got %s", svg[:min(200, len(svg))])
	}

	pngPath := dir + "/android-chrome-192x192.png"
	if err := convertSvgToPng(readSvgFile(sourceLogoPath), pngPath, 192); err != nil {
		t.Fatal(err)
	}
	pwaIcon, err := os.Open(pngPath)
	if err != nil {
		t.Fatal(err)
	}
	defer pwaIcon.Close()
	icon, _, err := image.Decode(pwaIcon)
	if err != nil {
		t.Fatal(err)
	}
	assertRoundedSquare(t, pngPath, icon)
}

// assertRoundedSquare checks an icon to be transparent in its corners and painted in the
// middle of its edges and of its canvas.
func assertRoundedSquare(t *testing.T, name string, img image.Image) {
	t.Helper()
	b := img.Bounds()
	if b.Dx() != b.Dy() {
		t.Fatalf("%s: %dx%d is not square", name, b.Dx(), b.Dy())
	}
	for _, spot := range []struct {
		x, y   int
		opaque bool
	}{
		{0, 0, false}, {b.Dx() - 1, 0, false}, {0, b.Dy() - 1, false}, {b.Dx() - 1, b.Dy() - 1, false},
		{b.Dx() / 2, 1, true}, {1, b.Dy() / 2, true}, {b.Dx() / 2, b.Dy() / 2, true},
	} {
		_, _, _, a := img.At(b.Min.X+spot.x, b.Min.Y+spot.y).RGBA()
		if gotOpaque := a > 32768; gotOpaque != spot.opaque {
			t.Errorf("%s at (%d,%d): alpha %d, opaque=%v, want %v", name, spot.x, spot.y, a>>8, gotOpaque, spot.opaque)
		}
	}
}

// The base64 blobs of the configuration are only for the icon generation and must
// not end up in the config file the frontend gets.
func TestLogoOverridesAreNotSentToFrontend(t *testing.T) {
	cfg := mustParseMainConfig(t, "customization:\n  logo: \""+base64.StdEncoding.EncodeToString([]byte("<svg/>"))+"\"\n")

	frontendConfig, err := json.Marshal(Data{Customization: cfg.Customization})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(frontendConfig), "logo") {
		t.Errorf("logo override leaked into the frontend config: %s", frontendConfig)
	}
}

// An overriding logo is reduced by 30% before its icons are generated out of it, the
// logo of CasaVue is not.
func TestShrinkLogoSvg(t *testing.T) {
	for _, tc := range []struct{ name, svg, expected string }{
		{"viewBox of the shipped logo", `<svg viewBox="0.00 0.00 637.00 637.00"><path/></svg>`, `<svg viewBox="0.00 0.00 637.00 637.00"><g transform="translate(95.55 95.55) scale(0.7 0.7)"><path/></g></svg>`},
		{"origin not at zero", `<svg viewBox="10 20 100 50"><path/></svg>`, `<svg viewBox="10 20 100 50"><g transform="translate(18 13.5) scale(0.7 0.7)"><path/></g></svg>`},
		{"comma separated", `<svg viewBox="0,0,100,100"><path/></svg>`, `<svg viewBox="0,0,100,100"><g transform="translate(15 15) scale(0.7 0.7)"><path/></g></svg>`},
		{"no viewBox to keep the logo centered with", `<svg><path/></svg>`, `<svg><path/></svg>`},
		{"viewBox which is not four numbers", `<svg viewBox="wide"><path/></svg>`, `<svg viewBox="wide"><path/></svg>`},
		{"empty canvas", `<svg viewBox="0 0 0 0"><path/></svg>`, `<svg viewBox="0 0 0 0"><path/></svg>`},
		{"self-closing root tag", `<svg viewBox="0 0 100 100"/>`, `<svg viewBox="0 0 100 100"/>`},
	} {
		if got := shrinkLogoSvg(tc.svg); got != tc.expected {
			t.Errorf("%s: got %s, want %s", tc.name, got, tc.expected)
		}
	}

	// the scaled group has to reach the rasterization too
	mainLogo, shrunk := readSvgFile(sourceLogoPath), shrinkLogoSvg(readSvgFile(sourceLogoPath))
	config.Customization.Colors.Theme = "#deaded"
	full, reduced := drawnWidth(svgToRaster(mainLogo, 200)), drawnWidth(svgToRaster(shrunk, 200))
	if ratio := float64(reduced) / float64(full); ratio < 0.63 || ratio > 0.77 {
		t.Errorf("an overriding logo is not drawn 30 percent smaller: %d pixels instead of %d", reduced, full)
	}
}

// drawnWidth is the width of what an image has drawn on the transparent background of
// an SVG, measured on the dark logo of CasaVue.
func drawnWidth(img image.Image) int {
	side := img.Bounds().Dx()
	first, last := side, -1
	for x := 0; x < side; x++ {
		for y := 0; y < side; y++ {
			if r, _, _, _ := img.At(x, y).RGBA(); r < 6553 {
				first, last = min(first, x), max(last, x)
				break
			}
		}
	}
	return last - first + 1
}
