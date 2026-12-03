package frontend

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/ReanSn0w/justkb/internal/palette"
	"image/png"
	"io/fs"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestBrandingAssets(t *testing.T) {
	for _, bg := range []string{DefaultIconColor, "#FFFFFF", "#111111"} {
		t.Run(bg, func(t *testing.T) {
			files, head := brandingAssets(Branding{Name: `Name "<script>"`, Color: bg})
			if strings.Contains(head, "<script>") || !strings.Contains(head, "&lt;script&gt;") {
				t.Fatal("unescaped metadata")
			}
			var manifest struct {
				Name  string
				ID    string
				Icons []struct{ Src string }
			}
			if err := json.Unmarshal(files["/manifest.webmanifest"], &manifest); err != nil {
				t.Fatal(err)
			}
			if manifest.Name != `Name "<script>"` || manifest.ID != "/" || len(manifest.Icons) != 3 {
				t.Fatalf("manifest: %+v", manifest)
			}
			img, err := png.Decode(bytes.NewReader(files["/icon-512.png"]))
			if err != nil {
				t.Fatal(err)
			}
			if img.Bounds().Dx() != 512 {
				t.Fatal("size")
			}
			for _, point := range [][2]int{{0, 0}, {154, 169}} {
				r, g, b, a := img.At(point[0], point[1]).RGBA()
				want := iconColor(bg)
				if uint8(r>>8) != want.R || uint8(g>>8) != want.G || uint8(b>>8) != want.B || a != 65535 {
					t.Fatal("background or creation-field cutout mismatch")
				}
			}
			if !bytes.Contains(files["/favicon.svg"], []byte(`x="26.5" y="29" width="7" height="8"`)) {
				t.Fatal("missing creation-field cutout")
			}
		})
	}
	a, _ := brandingAssets(Branding{Name: "One"})
	b, _ := brandingAssets(Branding{Name: "One", Color: "#FF0000"})
	if bytes.Equal(a["/manifest.webmanifest"], b["/manifest.webmanifest"]) {
		t.Fatal("branding fingerprint unchanged")
	}
}
func TestBrandingHTTP(t *testing.T) {
	h := Handler(Branding{Name: `A < B`, Color: "#FF0000"})
	for _, test := range []struct{ path, content string }{{"/manifest.webmanifest", "application/manifest+json"}, {"/favicon.svg", "image/svg+xml"}, {"/apple-touch-icon.png", "image/png"}, {"/favicon.ico", "image/x-icon"}} {
		r := httptest.NewRecorder()
		h.ServeHTTP(r, httptest.NewRequest("GET", test.path, nil))
		if r.Code != 200 || r.Header().Get("Content-Type") != test.content {
			t.Fatalf("%s: %d %s", test.path, r.Code, r.Header().Get("Content-Type"))
		}
	}
	if _, err := fs.Stat(assets, "dist/index.html"); err == nil {
		for _, path := range []string{"/cards/example", "/index.html", "/"} {
			r := httptest.NewRecorder()
			h.ServeHTTP(r, httptest.NewRequest("GET", path, nil))
			if !strings.Contains(r.Body.String(), "<title>A &lt; B</title>") {
				t.Fatalf("runtime title missing at %s", path)
			}
		}
	}
}

func TestIconSilhouetteAndCutout(t *testing.T) {
	bg := iconColor("#275DA8")
	fg := foreground(bg)
	for _, size := range []int{16, 32, 180, 512} {
		img, err := png.Decode(bytes.NewReader(iconPNG(size, bg, fg)))
		if err != nil {
			t.Fatal(err)
		}
		// Below the left and middle columns, but inside the tall right column.
		for _, sample := range []struct {
			x, y   float64
			filled bool
		}{
			{30, 70, false}, {50, 60, false}, {70, 68, true}, {30, 45, true},
		} {
			r, g, b, _ := img.At(int(sample.x*float64(size)/100), int(sample.y*float64(size)/100)).RGBA()
			want := bg
			if sample.filled {
				want = fg
			}
			if uint8(r>>8) != want.R || uint8(g>>8) != want.G || uint8(b>>8) != want.B {
				t.Fatalf("size %d: unexpected silhouette at %v", size, sample)
			}
		}
		// At least one background-dominant pixel remains inside the small creation field.
		found := false
		for y := int(.29 * float64(size)); y < int(.39*float64(size)); y++ {
			for x := int(.26 * float64(size)); x < int(.34*float64(size)); x++ {
				r, _, _, _ := img.At(x, y).RGBA()
				if uint8(r>>8) < 130 {
					found = true
				}
			}
		}
		if !found {
			t.Fatalf("size %d: creation field disappeared", size)
		}
	}
	// Every foreground corner remains within the maskable safe circle.
	for _, rect := range geometry(false) {
		if rect.cutout {
			continue
		}
		for _, x := range []float64{rect.x, rect.x + rect.w} {
			for _, y := range []float64{rect.y, rect.y + rect.h} {
				if (x-50)*(x-50)+(y-50)*(y-50) > 40*40 {
					t.Fatal("mark exceeds maskable safe zone")
				}
			}
		}
	}
}

func TestPaletteBranding(t *testing.T) {
	for _, family := range palette.All() {
		light, dark := palette.Resolve(family.Key)
		bg := iconColor(family.Key)
		fg := foreground(bg)
		svg := string(iconSVG(family.Key, fmt.Sprintf("#%02X%02X%02X", fg.R, fg.G, fg.B)))
		if !strings.Contains(svg, light.Accent) || !strings.Contains(svg, dark.Accent) || !strings.Contains(svg, "prefers-color-scheme:dark") {
			t.Fatalf("missing themed SVG for %s", family.Key)
		}
		for _, shade := range []string{light.Accent, dark.Accent} {
			background := iconColor(shade)
			text := foreground(background)
			a, b := luminance(background), luminance(text)
			if a < b {
				a, b = b, a
			}
			if (a+.05)/(b+.05) < 4.5 {
				t.Fatalf("contrast for %s", family.Key)
			}
		}
	}
	first, head := brandingAssets(Branding{Color: "sapphire"})
	second, otherHead := brandingAssets(Branding{Color: "emerald"})
	if bytes.Equal(first["/icon-192.png"], second["/icon-192.png"]) || head == otherHead {
		t.Fatal("instances must have distinct assets and fingerprints")
	}
	if !strings.Contains(head, "--j-accent:light-dark(#275da8,#9ac1fa)") {
		t.Fatal("missing runtime accent")
	}
}
