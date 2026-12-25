package write_test

import (
	"strings"
	"testing"

	"github.com/MarkRosemaker/codegen/source"
	"github.com/MarkRosemaker/codegen/write"
	"github.com/spf13/afero"
)

// recorded is what a Writer reported, in order.
type recorded []string

func newWriter(fs afero.Fs, rec *recorded) *write.Writer {
	return write.New(
		write.WithFs(fs),
		write.OnChanged(func(path string, created bool) {
			if created {
				*rec = append(*rec, "created "+path)
			} else {
				*rec = append(*rec, "changed "+path)
			}
		}),
		write.OnUnchanged(func(path string) { *rec = append(*rec, "unchanged "+path) }),
	)
}

func read(t *testing.T, fs afero.Fs, path string) string {
	t.Helper()

	b, err := afero.ReadFile(fs, path)
	if err != nil {
		t.Fatal(err)
	}

	return string(b)
}

// A file is written where it is new or changed, into folders made for it, and left alone where it holds the same.
func TestBytes_OnlyOnChange(t *testing.T) {
	t.Parallel()

	fs := afero.NewMemMapFs()

	var rec recorded

	w := newWriter(fs, &rec)

	for _, content := range []string{"a", "a", "b"} {
		if err := w.Bytes("out/deep/file.txt", []byte(content)); err != nil {
			t.Fatal(err)
		}
	}

	want := "created out/deep/file.txt, unchanged out/deep/file.txt, changed out/deep/file.txt"
	if got := strings.Join(rec, ", "); got != want {
		t.Errorf("reported %s, want %s", got, want)
	}

	if got := read(t, fs, "out/deep/file.txt"); got != "b" {
		t.Errorf("holds %q, want b", got)
	}
}

func TestBytes_Formats(t *testing.T) {
	t.Parallel()

	goOpts := write.WithGo(source.Options{Imports: map[string]string{"errors": "errors"}, LangVersion: "go1.25"})
	src := []byte("package p\nfunc f() error { return errors.New(\"x\") }\n")

	for _, tc := range []struct {
		name, path, content, want string
		opts                      []write.Option
	}{
		{
			name: "Go, with its imports", path: "p.go", content: string(src), opts: []write.Option{goOpts},
			want: "package p\n\nimport (\n\t\"errors\"\n)\n\nfunc f() error { return errors.New(\"x\") }\n",
		},
		// without the table, formatting would drop the imports the code needs
		{name: "Go, without a table", path: "p.go", content: string(src), want: string(src)},
		{name: "JSON", path: "a.json", content: `{"a":[1,2]}`, want: "{\n\t\"a\": [\n\t\t1,\n\t\t2\n\t]\n}\n"},
		{name: "another kind, as it is", path: "a.txt", content: "  a\n\n", want: "  a\n\n"},
		{
			name: "not formatted, for one call", path: "a.json", content: `{"a":1}`, want: `{"a":1}`,
			opts: []write.Option{write.WithFormatting(false)},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			fs := afero.NewMemMapFs()

			var rec recorded
			if err := newWriter(fs, &rec).Bytes(tc.path, []byte(tc.content), tc.opts...); err != nil {
				t.Fatal(err)
			}

			if got := read(t, fs, tc.path); got != tc.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, tc.want)
			}
		})
	}
}

// Content that does not parse as its kind is an error, and nothing is written.
func TestBytes_FormatError(t *testing.T) {
	t.Parallel()

	fs := afero.NewMemMapFs()

	var rec recorded
	if err := newWriter(fs, &rec).Bytes("a.json", []byte("{")); err == nil {
		t.Fatal("got no error")
	}

	if len(rec) != 0 {
		t.Errorf("reported %v, want nothing", rec)
	}
}

func TestJSON(t *testing.T) {
	t.Parallel()

	fs := afero.NewMemMapFs()

	var rec recorded

	w := newWriter(fs, &rec)

	for range 2 {
		if err := w.JSON("a.json", map[string]int{"a": 1}); err != nil {
			t.Fatal(err)
		}
	}

	if got, want := read(t, fs, "a.json"), "{\n\t\"a\": 1\n}\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}

	if got, want := strings.Join(rec, ", "), "created a.json, unchanged a.json"; got != want {
		t.Errorf("reported %s, want %s", got, want)
	}

	if err := w.JSON("b.json", make(chan int)); err == nil {
		t.Error("a value JSON cannot hold: got no error")
	}
}

// encoding/json/v2 writes the members of a map in any order: sorted, the same map is the same file each time.
func TestJSON_SortsMaps(t *testing.T) {
	t.Parallel()

	fs := afero.NewMemMapFs()

	var rec recorded

	w := newWriter(fs, &rec)

	for range 20 {
		if err := w.JSON("a.json", map[string]int{"d": 4, "b": 2, "a": 1, "c": 3}); err != nil {
			t.Fatal(err)
		}

		if got, want := read(t, fs, "a.json"), "{\n\t\"a\": 1,\n\t\"b\": 2,\n\t\"c\": 3,\n\t\"d\": 4\n}\n"; got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
	}
}

// What a reader reads is written as it is, and reported as any other file is.
func TestReader(t *testing.T) {
	t.Parallel()

	fs := afero.NewMemMapFs()

	var rec recorded

	w := newWriter(fs, &rec)

	for range 2 {
		if err := w.Reader("img/a.json", strings.NewReader(`{"raw":true}`)); err != nil {
			t.Fatal(err)
		}
	}

	if got := read(t, fs, "img/a.json"); got != `{"raw":true}` {
		t.Errorf("holds %q, want it as read", got)
	}

	if got, want := strings.Join(rec, ", "), "created img/a.json, unchanged img/a.json"; got != want {
		t.Errorf("reported %s, want %s", got, want)
	}
}
