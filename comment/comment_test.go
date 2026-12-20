package comment_test

import (
	"testing"

	"github.com/MarkRosemaker/codegen/comment"
)

func TestGo(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct{ name, in, want string }{
		{"empty", " \n\t", ""},
		{"one line", "  Returns an index.  ", "// Returns an index."},
		{"Windows and old Mac newlines", "a\r\nb\rc", "// a\n// b\n// c"},
		{
			// a docstring indents the lines after the first; they are prose, not code
			"docstring",
			"Returns an index.\n\n    It links to the docs.\n\n    ## Usage\n\n    - one\n      continued",
			"// Returns an index.\n// \n// It links to the docs.\n// \n// ## Usage\n// \n// - one\n//   continued",
		},
		{"a line indented less than the rest", "a\n    b\n  c", "// a\n//   b\n// c"},
		{"a blank line shorter than the indentation", "a\n    b\n \n    c", "// a\n// b\n// \n// c"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := comment.Go(tc.in); got != tc.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, tc.want)
			}
		})
	}
}
