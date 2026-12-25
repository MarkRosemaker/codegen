package golden_test

import (
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"testing"

	"github.com/MarkRosemaker/codegen/golden"
	"github.com/spf13/afero"
)

// recorder is a testing.TB that keeps what is reported instead of failing the test.
type recorder struct {
	testing.TB

	reports []string
}

func (r *recorder) Helper() {}

func (r *recorder) Errorf(format string, args ...any) {
	r.reports = append(r.reports, fmt.Sprintf(format, args...))
}

func (r *recorder) Fatal(args ...any) { r.reports = append(r.reports, fmt.Sprint(args...)) }

func files(t *testing.T, m map[string]string) afero.Fs {
	t.Helper()

	fs := afero.NewMemMapFs()
	for path, content := range m {
		if err := afero.WriteFile(fs, path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	return fs
}

func TestCompare(t *testing.T) {
	t.Parallel()

	want := files(t, map[string]string{
		"a.go":           "package a\n\nfunc A() {}\n",
		"sub/b.json":     "{}\n",
		"a_test.go":      "written by hand",
		"missing.gen.go": "package a\n",
	})
	got := files(t, map[string]string{
		"a.go":       "package a\n\nfunc B() {}\n",
		"sub/b.json": "{}\n",
		"extra.go":   "package a\n",
	})

	r := &recorder{TB: t}
	golden.Compare(r, want, got, golden.Skip(func(path string) bool { return strings.HasSuffix(path, "_test.go") }))

	wantReports := []string{
		"a.go:3 differs\nwant: func A() {}\n got: func B() {}",
		"missing.gen.go: not generated",
		"extra.go: generated, but not in the golden directory",
	}
	if len(r.reports) != len(wantReports) {
		t.Fatalf("reported %q, want %q", r.reports, wantReports)
	}

	for i, w := range wantReports {
		if !strings.HasPrefix(r.reports[i], w) {
			t.Errorf("report %d = %q, want it to begin %q", i, r.reports[i], w)
		}
	}

	same := &recorder{TB: t}
	golden.Compare(same, got, got)

	if len(same.reports) != 0 {
		t.Errorf("the same files: reported %q", same.reports)
	}
}

func TestBytes_EndOfFile(t *testing.T) {
	t.Parallel()

	r := &recorder{TB: t}
	golden.Bytes(r, "a.txt", []byte("one\ntwo"), []byte("one"))

	if want := "a.txt:2 differs\nwant: two\n got: (end of file)"; len(r.reports) != 1 || r.reports[0] != want {
		t.Errorf("reported %q, want %q", r.reports, want)
	}
}

// interactions writes itself, as a list of recorded interactions does.
type interactions []string

func (ias interactions) MarshalWrite(w io.Writer) error {
	_, err := io.WriteString(w, strings.Join(ias, ",")+"\n")
	return err
}

func TestWriteJSON(t *testing.T) {
	t.Parallel()

	fs := afero.NewMemMapFs()
	golden.WriteJSON(t, fs, "ir.json", map[string]int{"a": 1})
	golden.WriteJSON(t, fs, filepath.Join("api", "interactions.json"), interactions{"x", "y"})

	for path, want := range map[string]string{
		"ir.json": "{\n\t\"a\": 1\n}",
		filepath.Join("api", "interactions.json"): "x,y\n",
	} {
		b, err := afero.ReadFile(fs, path)
		if err != nil {
			t.Fatal(err)
		}

		if string(b) != want {
			t.Errorf("%s holds %q, want %q", path, b, want)
		}
	}

	r := &recorder{TB: t}
	golden.WriteJSON(r, fs, "bad.json", make(chan int))

	if len(r.reports) != 1 {
		t.Errorf("a value JSON cannot hold: reported %q", r.reports)
	}
}

func TestWriteJSON_SortsMaps(t *testing.T) {
	t.Parallel()

	fs := afero.NewMemMapFs()

	for range 20 {
		golden.WriteJSON(t, fs, "ir.json", map[string]int{"d": 4, "b": 2, "a": 1, "c": 3})

		b, err := afero.ReadFile(fs, "ir.json")
		if err != nil {
			t.Fatal(err)
		}

		if got, want := string(b), "{\n\t\"a\": 1,\n\t\"b\": 2,\n\t\"c\": 3,\n\t\"d\": 4\n}"; got != want {
			t.Fatalf("holds %q, want %q", got, want)
		}
	}
}
