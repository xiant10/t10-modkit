package textsearch

import (
	"slices"
	"strings"
	"testing"
)

func TestTerms(t *testing.T) {
	for _, c := range []struct {
		in   string
		want []string
	}{
		{"Paid LEAVE, paid leaves!", []string{"paid", "leave"}},
		{"Part KX-4417 in stock", []string{"part", "kx", "4417", "in", "stock"}},
		{"前沿工程师", []string{"前", "沿", "工", "程", "师", "前沿", "沿工", "工程", "程师"}},
		{"AI前沿", []string{"ai", "前", "沿", "前沿"}},
		{"年", []string{"年"}},
		{"「」 ...", nil},
	} {
		if got := Terms(c.in); !slices.Equal(got, c.want) {
			t.Errorf("Terms(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestQuestionTerms(t *testing.T) {
	// A run of characters asks by its pieces only; a lone character by itself.
	if got := questionTerms("前沿工程师 税"); !slices.Equal(got, []string{"前沿", "沿工", "工程", "程师", "税"}) {
		t.Fatalf("%q", got)
	}
}

func TestStem(t *testing.T) {
	for in, want := range map[string]string{
		"leaves": "leave", "policies": "policy", "classes": "class", "boxes": "box", "branches": "branch",
		"status": "status", "analysis": "analysis", "address": "address", "days": "day", "bus": "bus", "kx4417s": "kx4417s",
	} {
		if got := Stem(in); got != want {
			t.Errorf("Stem(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestQuery(t *testing.T) {
	if q := Query("工程师 it's"); q != `'工程' | '程师' | 'it' | 's'` {
		t.Fatalf("%s", q)
	}
	if Query("？！") != "" {
		t.Fatal("punctuation made a query")
	}
	if q := Query(`a\b`); q != `'a' | 'b'` {
		t.Fatal(q)
	}
}

func TestVectorWithin(t *testing.T) {
	v := VectorWithin(strings.Repeat("alpha beta gamma delta ", 3), 16)
	if v != `'alpha' 'beta'` {
		t.Fatalf("%q", v)
	}
}

func TestPhrases(t *testing.T) {
	got := Phrases(`Where is part KX-4417 or "Paid Leave", 「年假规定」, v1.2, A12, 2024, e-mail?`)
	want := []string{"paid leave", "年假规定", "kx-4417", "v1.2", "a12"}
	if !slices.Equal(got, want) {
		t.Fatalf("%q", got)
	}
}

func TestHeadings(t *testing.T) {
	text := "Company Handbook\n\n第一章 总则\n本规范适用于全体员工。\n一、工作职责\n负责客户现场部署。\n1.2 Scope of work\nThe scope is defined below.\n\nOverview\n\n12\n\nII\n\n1.3 This line is a sentence wrapped across two lines because it is long\nACME Confidential\nbody\nACME Confidential\nbody\nACME Confidential\n"
	hs := Headings(text)
	var names []string
	for _, h := range hs {
		names = append(names, h.Text)
		if got := string([]rune(text)[h.Offset : h.Offset+len([]rune(h.Text))]); got != h.Text {
			t.Errorf("offset of %q points at %q", h.Text, got)
		}
	}
	want := []string{"Company Handbook", "第一章 总则", "一、工作职责", "1.2 Scope of work", "Overview"}
	if !slices.Equal(names, want) {
		t.Fatalf("%q", names)
	}
}
