package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode/utf8"
)

const fallbackColor = "#8b949e"

var colors = map[string]string{
	"C":           "#555555",
	"C#":          "#178600",
	"C++":         "#f34b7d",
	"CMake":       "#da3434",
	"CSS":         "#663399",
	"Clojure":     "#db5855",
	"Dart":        "#00b4ab",
	"Dockerfile":  "#384d54",
	"Elixir":      "#6e4a7e",
	"Elm":         "#60b5cc",
	"Emacs Lisp":  "#c065db",
	"Erlang":      "#b83998",
	"Fish":        "#4aae47",
	"Go":          "#00add8",
	"GraphQL":     "#e10098",
	"Groovy":      "#4298b8",
	"HCL":         "#844fba",
	"HTML":        "#e34c26",
	"Haskell":     "#5e5086",
	"JSON":        "#292929",
	"JSX":         "#f1e05a",
	"Java":        "#b07219",
	"JavaScript":  "#f1e05a",
	"Julia":       "#a270ba",
	"Just":        "#384d54",
	"Kotlin":      "#a97bff",
	"Less":        "#1d365d",
	"Lua":         "#000080",
	"Makefile":    "#427819",
	"Markdown":    "#083fa1",
	"Nix":         "#7e7eff",
	"OCaml":       "#ef7a08",
	"Objective-C": "#438eff",
	"PHP":         "#4f5d95",
	"Perl":        "#0298c3",
	"PowerShell":  "#012456",
	"Protobuf":    "#6a737d",
	"Python":      "#3572a5",
	"R":           "#198ce7",
	"Ruby":        "#701516",
	"Rust":        "#dea584",
	"SCSS":        "#c6538c",
	"SQL":         "#e38c00",
	"Scala":       "#c22d40",
	"Shell":       "#89e051",
	"Svelte":      "#ff3e00",
	"Swift":       "#f05138",
	"TOML":        "#9c4221",
	"TSX":         "#3178c6",
	"TeX":         "#3d6117",
	"TypeScript":  "#3178c6",
	"Vim script":  "#199f4b",
	"Vue":         "#41b883",
	"XML":         "#0060ac",
	"YAML":        "#cb171e",
	"Zig":         "#ec915c",
	"Zsh":         "#89e051",
}

const minLightness = 0.4

var (
	colorPrefixes  = buildColorPrefixes()
	fallbackPrefix = colorPrefix(fallbackColor)
)

func buildColorPrefixes() map[string]string {
	prefixes := make(map[string]string, len(colors))
	for language, hex := range colors {
		prefixes[language] = colorPrefix(hex)
	}
	return prefixes
}

func colorPrefix(hex string) string {
	r, g, b := readable(parseHex(hex))
	return fmt.Sprintf("\x1b[38;2;%d;%d;%dm", r, g, b)
}

func paint(language, text string) string {
	prefix, ok := colorPrefixes[language]
	if !ok {
		prefix = fallbackPrefix
	}
	return prefix + text + "\x1b[39m"
}

func paintWarningBar(text string, width int) string {
	padded := text + strings.Repeat(" ", max(0, width-utf8.RuneCountInString(text)))
	return fmt.Sprintf("\x1b[48;2;185;45;45;38;2;255;255;255;1m%s\x1b[0m", padded)
}

func rgb(language string) (r, g, b float64) {
	hex, ok := colors[language]
	if !ok {
		hex = fallbackColor
	}
	return parseHex(hex)
}

func parseHex(hex string) (r, g, b float64) {
	value, _ := strconv.ParseUint(hex[1:], 16, 32)
	return float64(value >> 16), float64(value >> 8 & 0xff), float64(value & 0xff)
}

func readable(r, g, b float64) (int, int, int) {
	lightness := (0.2126*r + 0.7152*g + 0.0722*b) / 255
	mix := max(0, (minLightness-lightness)/(1-lightness))
	lighten := func(c float64) int { return int(math.Round(c + (255-c)*mix)) }
	return lighten(r), lighten(g), lighten(b)
}
