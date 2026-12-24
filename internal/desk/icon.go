package desk

import (
	"crypto/sha1"
	"encoding/hex"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"

	"github.com/Szmelc-INC/Hyperspace/internal/core"
)

// ThemeIcon renders a small palette preview (cached by content) for menus.
func ThemeIcon(e *core.Env, t *Theme) string {
	roles := []string{"bg", "surface", "accent", "accent_text", "highlight", "fg"}
	var key strings.Builder
	for _, r := range roles {
		key.WriteString(t.Get(r))
	}
	sum := sha1.Sum([]byte(key.String()))
	path := filepath.Join(e.CacheDir(), "themes", t.Name+"-"+hex.EncodeToString(sum[:6])+".png")
	if exists(path) {
		return path
	}
	const w, h = 96, 96
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	fill := func(x0, y0, x1, y1 int, col string) {
		r, g, b, _ := RGBA(col)
		c := color.RGBA{uint8(r), uint8(g), uint8(b), 255}
		for y := y0; y < y1; y++ {
			for x := x0; x < x1; x++ {
				img.Set(x, y, c)
			}
		}
	}
	fill(0, 0, w, h, t.Get("bg"))
	fill(0, 60, w, h, t.Get("surface"))
	stripes := roles[2:]
	sw := w / len(stripes)
	for i, r := range stripes {
		fill(i*sw+4, 66, (i+1)*sw-4, h-6, t.Get(r))
	}
	fill(10, 14, 86, 24, t.Get("fg"))
	fill(10, 32, 60, 40, t.Get("fg_dim"))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return ""
	}
	f, err := os.Create(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	if png.Encode(f, img) != nil {
		return ""
	}
	return path
}
