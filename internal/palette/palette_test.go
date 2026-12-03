package palette

import "testing"

func TestCatalog(t *testing.T) {
	if len(All()) != 14 {
		t.Fatal("catalog size")
	}
	seen := map[string]bool{}
	for _, f := range All() {
		if seen[f.Key] {
			t.Fatal("duplicate key")
		}
		seen[f.Key] = true
		for _, s := range []Shades{f.Light, f.Dark} {
			if !hex.MatchString(s.Accent) || !hex.MatchString(s.Soft) || !hex.MatchString(s.Text) {
				t.Fatal(f.Key)
			}
		}
		light, dark := Resolve(f.Key)
		if light != f.Light || dark != f.Dark {
			t.Fatal(f.Key)
		}
	}
}
func TestLegacy(t *testing.T) {
	l, d := Resolve("#123456")
	if l.Accent != "#123456" || d.Accent != "#123456" {
		t.Fatal("legacy changed")
	}
	if _, ok := Find("#275da9"); ok {
		t.Fatal("must not approximate")
	}
}
