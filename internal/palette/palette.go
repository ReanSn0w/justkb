// Package palette owns the shared, stable JKB color catalog.
package palette

import (
	"embed"
	"encoding/json"
	"regexp"
	"strings"
)

//go:embed colors.json
var files embed.FS

type Shades struct {
	Accent string `json:"accent"`
	Soft   string `json:"soft"`
	Text   string `json:"text"`
}
type Family struct {
	Number int    `json:"number"`
	Name   string `json:"name"`
	Key    string `json:"key"`
	Light  Shades `json:"light"`
	Dark   Shades `json:"dark"`
}

var catalog = func() []Family {
	data, err := files.ReadFile("colors.json")
	if err != nil {
		panic(err)
	}
	var result []Family
	if err := json.Unmarshal(data, &result); err != nil {
		panic(err)
	}
	return result
}()

func All() []Family { return append([]Family(nil), catalog...) }
func Find(value string) (Family, bool) {
	for _, f := range catalog {
		if strings.EqualFold(value, f.Key) || strings.EqualFold(value, f.Light.Accent) {
			return f, true
		}
	}
	return Family{}, false
}

var hex = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

// Normalize accepts named families and legacy HEX. Empty values retain the default behavior.
func Normalize(value string) (string, bool) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "sapphire", true
	}
	if f, ok := Find(value); ok && !strings.HasPrefix(value, "#") {
		return f.Key, true
	}
	if hex.MatchString(value) {
		return strings.ToUpper(value), true
	}
	return "", false
}
func Resolve(value string) (Shades, Shades) {
	if f, ok := Find(value); ok {
		return f.Light, f.Dark
	}
	if !hex.MatchString(value) {
		f, _ := Find("sapphire")
		return f.Light, f.Dark
	}
	return Shades{Accent: value}, Shades{Accent: value}
}
