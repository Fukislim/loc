package main

import (
	"bytes"
	"path/filepath"
	"strings"
)

type language struct {
	name             string
	extensions       []string
	filenames        []string
	lineComments     []string
	blockStart       string
	blockEnd         string
	branches         []string
	lineCommentBytes [][]byte
	blockStartBytes  []byte
	blockEndBytes    []byte
	matcher          *branchMatcher
	prose            bool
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

func (lang language) branching(keywords ...string) language {
	lang.branches = keywords
	return lang
}

var (
	cBranches     = []string{"if", "for", "while", "case", "catch", "&&", "||"}
	rubyBranches  = []string{"if", "elsif", "unless", "while", "until", "for", "when", "rescue", "&&", "||", "and", "or"}
	shellBranches = []string{"if", "elif", "for", "while", "until", "case", "&&", "||"}
	mlBranches    = []string{"if", "case", "match", "when", "&&", "||"}
	lispBranches  = []string{"if", "when", "unless", "cond", "case", "loop", "while"}
)

var languages = []language{
	cStyle("C", ".c", ".h").branching(cBranches...),
	cStyle("C++", ".cc", ".cpp", ".cxx", ".hh", ".hpp", ".hxx").branching(cBranches...),
	cStyle("C#", ".cs").branching(append(cBranches, "foreach")...),
	cStyle("CSS", ".css"),
	cStyle("Dart", ".dart").branching(cBranches...),
	cStyle("Go", ".go").branching(cBranches...),
	cStyle("Groovy", ".groovy", ".gradle").branching(cBranches...),
	cStyle("Java", ".java").branching(cBranches...),
	cStyle("JavaScript", ".js", ".mjs", ".cjs").branching(cBranches...),
	cStyle("JSX", ".jsx").branching(cBranches...),
	cStyle("Kotlin", ".kt", ".kts").branching(append(cBranches, "when")...),
	cStyle("Less", ".less"),
	cStyle("Objective-C", ".m", ".mm").branching(cBranches...),
	cStyle("Protobuf", ".proto"),
	cStyle("Rust", ".rs").branching(append(cBranches, "=>")...),
	cStyle("Scala", ".scala", ".sc").branching(cBranches...),
	cStyle("SCSS", ".scss").branching("@if", "@else", "@for", "@each", "@while"),
	cStyle("Swift", ".swift").branching(append(cBranches, "guard")...),
	cStyle("TSX", ".tsx").branching(cBranches...),
	cStyle("TypeScript", ".ts", ".mts", ".cts").branching(cBranches...),
	{name: "Zig", extensions: []string{".zig"}, lineComments: []string{"//"}, branches: cBranches},
	{name: "PHP", extensions: []string{".php"}, lineComments: []string{"//", "#"}, blockStart: "/*", blockEnd: "*/", branches: append(cBranches, "elseif", "foreach")},
	{name: "HCL", extensions: []string{".tf", ".tfvars", ".hcl"}, lineComments: []string{"#", "//"}, blockStart: "/*", blockEnd: "*/"},
	{name: "Nix", extensions: []string{".nix"}, lineComments: []string{"#"}, blockStart: "/*", blockEnd: "*/", branches: []string{"if", "&&", "||"}},
	{name: "SQL", extensions: []string{".sql"}, lineComments: []string{"--"}, blockStart: "/*", blockEnd: "*/", branches: []string{"WHEN", "when"}},
	{name: "Lua", extensions: []string{".lua"}, lineComments: []string{"--"}, blockStart: "--[[", blockEnd: "]]", branches: []string{"if", "elseif", "for", "while", "repeat", "and", "or"}},
	{name: "Haskell", extensions: []string{".hs"}, lineComments: []string{"--"}, blockStart: "{-", blockEnd: "-}", branches: mlBranches},
	{name: "Elm", extensions: []string{".elm"}, lineComments: []string{"--"}, blockStart: "{-", blockEnd: "-}", branches: mlBranches},
	{name: "OCaml", extensions: []string{".ml", ".mli"}, blockStart: "(*", blockEnd: "*)", branches: mlBranches},
	{name: "PowerShell", extensions: []string{".ps1", ".psm1"}, lineComments: []string{"#"}, blockStart: "<#", blockEnd: "#>", branches: []string{"if", "elseif", "for", "foreach", "while", "catch", "-and", "-or"}},
	{name: "Erlang", extensions: []string{".erl", ".hrl"}, lineComments: []string{"%"}, branches: []string{"if", "case", "receive", "when", "catch"}},
	{name: "TeX", extensions: []string{".tex", ".sty"}, lineComments: []string{"%"}},
	{name: "Clojure", extensions: []string{".clj", ".cljs", ".cljc", ".edn"}, lineComments: []string{";"}, branches: lispBranches},
	{name: "Emacs Lisp", extensions: []string{".el"}, lineComments: []string{";"}, branches: lispBranches},
	{name: "Vim script", extensions: []string{".vim"}, lineComments: []string{"\""}, branches: []string{"if", "elseif", "for", "while", "catch", "&&", "||"}},
	{name: "Vue", extensions: []string{".vue"}, lineComments: []string{"//"}, blockStart: "<!--", blockEnd: "-->", branches: cBranches},
	{name: "Svelte", extensions: []string{".svelte"}, lineComments: []string{"//"}, blockStart: "<!--", blockEnd: "-->", branches: cBranches},
	hashStyle("Elixir", ".ex", ".exs").branching("if", "unless", "case", "cond", "with", "rescue", "&&", "||", "and", "or"),
	hashStyle("Fish", ".fish").branching("if", "for", "while", "case", "and", "or", "&&", "||"),
	hashStyle("GraphQL", ".graphql", ".gql"),
	hashStyle("Julia", ".jl").branching("if", "elseif", "for", "while", "catch", "&&", "||"),
	hashStyle("Perl", ".pl", ".pm").branching("if", "elsif", "unless", "for", "foreach", "while", "until", "&&", "||", "and", "or"),
	hashStyle("Python", ".py", ".pyi").branching("if", "elif", "for", "while", "except", "case", "and", "or"),
	hashStyle("R", ".r").branching("if", "for", "while", "&&", "||"),
	hashStyle("Ruby", ".rb", ".rake").branching(rubyBranches...),
	hashStyle("Shell", ".sh", ".bash").branching(shellBranches...),
	hashStyle("TOML", ".toml"),
	hashStyle("YAML", ".yaml", ".yml"),
	hashStyle("Zsh", ".zsh").branching(shellBranches...),
	{name: "CMake", extensions: []string{".cmake"}, filenames: []string{"CMakeLists.txt"}, lineComments: []string{"#"}, branches: []string{"if", "elseif", "foreach", "while"}},
	{name: "Dockerfile", extensions: []string{".dockerfile"}, filenames: []string{"Dockerfile", "Containerfile"}, lineComments: []string{"#"}},
	{name: "Just", filenames: []string{"justfile", "Justfile", ".justfile"}, lineComments: []string{"#"}},
	{name: "Makefile", extensions: []string{".mk"}, filenames: []string{"Makefile", "makefile", "GNUmakefile"}, lineComments: []string{"#"}, branches: []string{"ifeq", "ifneq", "ifdef", "ifndef", "&&", "||"}},
	{name: "Ruby", filenames: []string{"Gemfile", "Rakefile"}, lineComments: []string{"#"}, branches: rubyBranches},
	markupStyle("HTML", ".html", ".htm"),
	markupStyle("XML", ".xml", ".xsd", ".xsl", ".plist"),
	markupStyle("Markdown", ".md", ".markdown"),
	plain("JSON", ".json", ".jsonc"),
}

var dataLanguageSet = map[string]bool{
	"JSON":     true,
	"Markdown": true,
	"TOML":     true,
	"XML":      true,
	"YAML":     true,
}

var proseLanguageSet = map[string]bool{
	"Markdown": true,
	"TeX":      true,
}

var byExtension, byFilename = indexLanguages(languages)

func indexLanguages(langs []language) (map[string]language, map[string]language) {
	extensions := make(map[string]language, len(langs)*2)
	filenames := make(map[string]language, 16)
	for i := range langs {
		lang := &langs[i]
		if len(lang.lineComments) > 0 {
			lang.lineCommentBytes = make([][]byte, len(lang.lineComments))
			for j, marker := range lang.lineComments {
				lang.lineCommentBytes[j] = []byte(marker)
			}
		}
		if lang.blockStart != "" {
			lang.blockStartBytes = []byte(lang.blockStart)
			lang.blockEndBytes = []byte(lang.blockEnd)
		}
		lang.matcher = compileBranchMatcher(lang.branches)
		lang.prose = proseLanguageSet[lang.name]
		for _, ext := range lang.extensions {
			extensions[ext] = *lang
		}
		for _, name := range lang.filenames {
			filenames[name] = *lang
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

func detectName(name string) (language, bool) {
	if lang, ok := byFilename[name]; ok {
		return lang, true
	}
	lang, ok := byExtension[strings.ToLower(filepath.Ext(name))]
	return lang, ok
}

func (lang *language) startsLineCommentBytes(line []byte) bool {
	for _, marker := range lang.lineCommentBytes {
		if bytes.HasPrefix(line, marker) {
			return true
		}
	}
	return false
}
