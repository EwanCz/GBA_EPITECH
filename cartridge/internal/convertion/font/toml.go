package font

import (
	"fmt"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

type FontConfig struct {
	Path         string   `toml:"path"`
	Output       string   `toml:"output"`
	GlyphSize    []int    `toml:"glyph_size"`
	GlyphPadding int      `toml:"glyph_padding"`
	Proportional bool     `toml:"proportional"`
	Ascii        [2]uint8 `toml:"ascii"`
}

type FontsConfig struct {
	Font map[string]FontConfig `toml:"font"`
}

func GetsFromToml(path string) (FontsConfig, error) {
	var assets FontsConfig
	md, err := toml.DecodeFile(path, &assets)
	if err != nil {
		return assets, err
	}
	if undecoded := md.Undecoded(); len(undecoded) > 0 {
		return assets, fmt.Errorf("unknown keys in %s: %v", path, undecoded)
	}

	dir := filepath.Dir(path)
	for k, font := range assets.Font {
		if !filepath.IsAbs(font.Path) {
			font.Path = filepath.Join(dir, font.Path)
		}
		assets.Font[k] = font
	}
	return assets, nil
}
