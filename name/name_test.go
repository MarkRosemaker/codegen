package name_test

import (
	"testing"

	"github.com/MarkRosemaker/codegen/name"
)

func TestPascal(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"background_job_ids": "BackgroundJobIDs",
		"list_urls":          "ListURLs",
		"api_ids_urls":       "APIIDsURLs", // two plurals in a row
		"ListAPIs":           "ListAPIs",   // already as Go writes it
		"ETFs":               "ETFs",
		"user_id":            "UserID",
	} {
		if got := name.Pascal(in); got != want {
			t.Errorf("Pascal(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestWords(t *testing.T) {
	t.Parallel()

	if got, want := name.Words("query[email], a-b_c"), "query email   a-b_c"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSpellLeadingDigits(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"4K":       "Four K",
		"1080p hd": "One Zero Eight Zero p hd",
		"k4":       "k4",
		"":         "",
		"   ":      "   ",
	} {
		if got := name.SpellLeadingDigits(in); got != want {
			t.Errorf("SpellLeadingDigits(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestIdent(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct{ made, original, want string }{
		{"Ref", "$ref", "Ref"},
		{"A-B", "a-b", "AB"},
		{"", "*", "U002A"},
		{"", "", "Empty"},
	} {
		if got := name.Ident(tc.made, tc.original); got != tc.want {
			t.Errorf("Ident(%q, %q) = %q, want %q", tc.made, tc.original, got, tc.want)
		}
	}

	if !name.IsIdent("a_B9") || name.IsIdent("a-b") {
		t.Error("IsIdent")
	}
}

func TestNumber(t *testing.T) {
	t.Parallel()

	a, b, c, d := "AB", "AB", "AB", "C"
	name.Number([]*string{&a, &b, &c, &d})

	if a != "AB" || b != "AB2" || c != "AB3" || d != "C" {
		t.Errorf("got %s %s %s %s, want AB AB2 AB3 C", a, b, c, d)
	}
}

func TestField(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"user_id":  "UserID",
		"pdf":      "PDF",
		"_id":      "UnderscoreID",
		"a.b":      "AB", // a dot between letters only separates words
		"url.path": "URLPath",
		"v1.5":     "V1Dot5", // next to a digit, it says something
		"total.":   "TotalDot",
		"c++":      "CPlusPlus",
		"C#":       "CSharp",
		"F#":       "FSharp",
		"4k":       "FourK",
		"error":    "Err",
		"*":        "U002A",
		"données":  "Données",
		"élan":     "Élan",
		"ñ-x":      "ÑX",
		"(paren)":  "Paren",
		"a/b":      "AB",
		"$ref":     "Ref",
		"query[q]": "QueryQ",
		"ı":        "I",  // dotless i upper-cases to an ASCII I
		"ß":        "Xß", // no capital of its own: exported by an X
	} {
		if got := name.Field(in); got != want {
			t.Errorf("Field(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestEnumConst(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"foo_bar":         "ColorFooBar",
		"PDF":             "ColorPDF",
		"C#":              "ColorCSharp",
		"1st":             "ColorOneSt",
		"*":               "ColorU002A",
		"a:b":             "ColorAb",
		"bundle.progress": "ColorBundleProgress",
		"vb.net":          "ColorVbNet",
		"1.25":            "ColorOneDot25",
		"ex-10.a":         "ColorEx10DotA",
	} {
		if got := name.EnumConst("Color", in); got != want {
			t.Errorf("EnumConst(Color, %q) = %q, want %q", in, got, want)
		}
	}
}
