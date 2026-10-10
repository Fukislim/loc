package main

import (
	"path/filepath"
	"strings"
)

type language struct {
	name         string
	extensions   []string
	filenames    []string
	lineComments []string
	blockStart   string
	blockEnd     string
}

func cStyle(name string, extensions ...string) language {
	return language{name: name, extensions: extensions, lineComments: []string{"//"}, blockStart: "/*", blockEnd: "*/"}
}

func hashStyle(name string, extensions ...string) language {
	return language{name: name, extensions: extensions, lineComments: []string{"#"}}
}

func markupStyle(name string, extensions ...string) language {
	return language{name: name, extensions: extensions, blockStart: "<!--", blockEnd: "-->"}
}

func plain(name string, extensions ...string) language {
	return language{name: name, extensions: extensions}
}

var languages = []language{
	cStyle("C", ".c", ".h"),
	cStyle("C++", ".cc", ".cpp", ".cxx", ".hh", ".hpp", ".hxx"),
	cStyle("C#", ".cs"),
	cStyle("CSS", ".css"),
	cStyle("Dart", ".dart"),
	cStyle("Go", ".go"),
	cStyle("Groovy", ".groovy", ".gradle"),
	cStyle("Java", ".java"),
	cStyle("JavaScript", ".js", ".mjs", ".cjs"),
	cStyle("JSX", ".jsx"),
	cStyle("Kotlin", ".kt", ".kts"),
	cStyle("Less", ".less"),
	cStyle("Objective-C", ".m", ".mm"),
	cStyle("Protobuf", ".proto"),
	cStyle("Rust", ".rs"),
	cStyle("Scala", ".scala", ".sc"),
	cStyle("SCSS", ".scss"),
	cStyle("Swift", ".swift"),
	cStyle("TSX", ".tsx"),
	cStyle("TypeScript", ".ts", ".mts", ".cts"),
	{name: "Zig", extensions: []string{".zig"}, lineComments: []string{"//"}},
	{name: "PHP", extensions: []string{".php"}, lineComments: []string{"//", "#"}, blockStart: "/*", blockEnd: "*/"},
	{name: "HCL", extensions: []string{".tf", ".tfvars", ".hcl"}, lineComments: []string{"#", "//"}, blockStart: "/*", blockEnd: "*/"},
	{name: "Nix", extensions: []string{".nix"}, lineComments: []string{"#"}, blockStart: "/*", blockEnd: "*/"},
	{name: "SQL", extensions: []string{".sql"}, lineComments: []string{"--"}, blockStart: "/*", blockEnd: "*/"},
	{name: "Lua", extensions: []string{".lua"}, lineComments: []string{"--"}, blockStart: "--[[", blockEnd: "]]"},
	{name: "Haskell", extensions: []string{".hs"}, lineComments: []string{"--"}, blockStart: "{-", blockEnd: "-}"},
	{name: "Elm", extensions: []string{".elm"}, lineComments: []string{"--"}, blockStart: "{-", blockEnd: "-}"},
	{name: "OCaml", extensions: []string{".ml", ".mli"}, blockStart: "(*", blockEnd: "*)"},
	{name: "PowerShell", extensions: []string{".ps1", ".psm1"}, lineComments: []string{"#"}, blockStart: "<#", blockEnd: "#>"},
	{name: "Erlang", extensions: []string{".erl", ".hrl"}, lineComments: []string{"%"}},
	{name: "TeX", extensions: []string{".tex", ".sty"}, lineComments: []string{"%"}},
	{name: "Clojure", extensions: []string{".clj", ".cljs", ".cljc", ".edn"}, lineComments: []string{";"}},
	{name: "Emacs Lisp", extensions: []string{".el"}, lineComments: []string{";"}},
	{name: "Vim script", extensions: []string{".vim"}, lineComments: []string{"\""}},
	{name: "Vue", extensions: []string{".vue"}, lineComments: []string{"//"}, blockStart: "<!--", blockEnd: "-->"},
	{name: "Svelte", extensions: []string{".svelte"}, lineComments: []string{"//"}, blockStart: "<!--", blockEnd: "-->"},
	hashStyle("Elixir", ".ex", ".exs"),
	hashStyle("Fish", ".fish"),
	hashStyle("GraphQL", ".graphql", ".gql"),
	hashStyle("Julia", ".jl"),
	hashStyle("Perl", ".pl", ".pm"),
	hashStyle("Python", ".py", ".pyi"),
	hashStyle("R", ".r"),
	hashStyle("Ruby", ".rb", ".rake"),
	hashStyle("Shell", ".sh", ".bash"),
	hashStyle("TOML", ".toml"),
	hashStyle("YAML", ".yaml", ".yml"),
	hashStyle("Zsh", ".zsh"),
	{name: "CMake", extensions: []string{".cmake"}, filenames: []string{"CMakeLists.txt"}, lineComments: []string{"#"}},
	{name: "Dockerfile", extensions: []string{".dockerfile"}, filenames: []string{"Dockerfile", "Containerfile"}, lineComments: []string{"#"}},
	{name: "Just", filenames: []string{"justfile", "Justfile", ".justfile"}, lineComments: []string{"#"}},
	{name: "Makefile", extensions: []string{".mk"}, filenames: []string{"Makefile", "makefile", "GNUmakefile"}, lineComments: []string{"#"}},
	{name: "Ruby", filenames: []string{"Gemfile", "Rakefile"}, lineComments: []string{"#"}},
	markupStyle("HTML", ".html", ".htm"),
	markupStyle("XML", ".xml", ".xsd", ".xsl", ".plist"),
	markupStyle("Markdown", ".md", ".markdown"),
	plain("JSON", ".json", ".jsonc"),
}

var dataLanguages = []string{"JSON", "Markdown", "TOML", "XML", "YAML"}

var byExtension, byFilename = indexLanguages(languages)

func indexLanguages(languages []language) (map[string]language, map[string]language) {
	extensions := map[string]language{}
	filenames := map[string]language{}
	for _, lang := range languages {
		for _, ext := range lang.extensions {
			extensions[ext] = lang
		}
		for _, name := range lang.filenames {
			filenames[name] = lang
		}
	}
	return extensions, filenames
}

func detect(path string) (language, bool) {
	base := filepath.Base(path)
	if lang, ok := byFilename[base]; ok {
		return lang, true
	}
	lang, ok := byExtension[strings.ToLower(filepath.Ext(base))]
	return lang, ok
}

func (lang language) startsLineComment(line string) bool {
	for _, marker := range lang.lineComments {
		if strings.HasPrefix(line, marker) {
			return true
		}
	}
	return false
}
