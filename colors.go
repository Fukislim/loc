package main

import (
	"fmt"
	"strconv"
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

func paint(language, text string) string {
	hex, ok := colors[language]
	if !ok {
		hex = fallbackColor
	}
	rgb, _ := strconv.ParseUint(hex[1:], 16, 32)
	return fmt.Sprintf("\x1b[38;2;%d;%d;%dm%s\x1b[0m", rgb>>16, rgb>>8&0xff, rgb&0xff, text)
}
