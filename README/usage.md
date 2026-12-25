```sh
go get github.com/MarkRosemaker/codegen
```

This generator makes an enum of a list of values:

```go
package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/MarkRosemaker/codegen/comment"
	"github.com/MarkRosemaker/codegen/name"
	"github.com/MarkRosemaker/codegen/source"
	"github.com/MarkRosemaker/codegen/write"
)

func main() {
	w := write.New(
		// every package the generated code may use, by the name it uses it by
		write.WithGo(source.Options{LangVersion: "go1.25", Imports: map[string]string{
			"fmt":    "fmt",
			"slices": "slices",
		}}),
		write.OnChanged(func(path string, created bool) { log.Printf("wrote %s", path) }),
		write.OnUnchanged(func(path string) { log.Printf("%s is up to date", path) }),
	)

	if err := w.Bytes("language/language.gen.go",
		enum("Language", "Language is what a program is written in.", "go", "c++", "F#", "vb.net")); err != nil {
		log.Fatal(err)
	}
}

func enum(typ, description string, values ...string) []byte {
	var b, all strings.Builder

	fmt.Fprintf(&b, "package %s\n\n%s\ntype %s string\n\nconst (\n", strings.ToLower(typ), comment.Go(description), typ)

	for _, v := range values {
		constant := name.EnumConst(typ, v)
		fmt.Fprintf(&b, "%s %s = %q\n", constant, typ, v)
		fmt.Fprintf(&all, "%s, ", constant)
	}

	fmt.Fprintf(&b, ")\n\n// Valid reports whether l is one of them.\nfunc (l %s) Valid() bool { return slices.Contains([]%s{%s}, l) }\n",
		typ, typ, strings.TrimSuffix(all.String(), ", "))

	return []byte(b.String())
}
```

It writes `language/language.gen.go`, with `slices` imported and `fmt` not, and says so. Run again, it leaves the file
alone:

```go
package language

import (
	"slices"
)

// Language is what a program is written in.
type Language string

const (
	LanguageGo        Language = "go"
	LanguageCPlusPlus Language = "c++"
	LanguageFSharp    Language = "F#"
	LanguageVbNet     Language = "vb.net"
)

// Valid reports whether l is one of them.
func (l Language) Valid() bool {
	return slices.Contains([]Language{LanguageGo, LanguageCPlusPlus, LanguageFSharp, LanguageVbNet}, l)
}
```
