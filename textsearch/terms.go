// Package textsearch turns text into the terms a module's full-text index
// holds, the same way for documents and questions. It needs nothing but
// Postgres: Chinese, Japanese and Korean text, which has no spaces, becomes
// overlapping two-character pieces, and other text whole lowercase words, so a
// question with no spaces still matches the phrases it shares with a document.
package textsearch

import (
	"regexp"
	"strings"
	"unicode"
)

// Version names how terms are made. Stored rows made by an older version are
// remade at start (documents.Store.Backfill), outlines included.
const Version = 3

// MaxQueryTerms bounds a question's terms.
const MaxQueryTerms = 64

// maxTermBytes keeps every term well inside Postgres's lexeme limit.
const maxTermBytes = 200

func cjk(r rune) bool {
	return unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana, unicode.Hangul)
}

// Terms lists a document's distinct terms in order of first appearance:
// words, and every single character as well as every two-character piece of
// Chinese, Japanese and Korean text, so a one-character question (税) finds
// the text it's part of (个人所得税).
func Terms(text string) []string { return terms(text, true) }

// questionTerms are a question's terms: a run of two or more characters
// becomes its two-character pieces only, since single characters match almost
// every passage, and a lone character stays itself.
func questionTerms(text string) []string { return terms(text, false) }

func terms(text string, document bool) []string {
	seen := map[string]bool{}
	var out []string
	add := func(t string) {
		if t == "" || len(t) > maxTermBytes || seen[t] {
			return
		}
		seen[t] = true
		out = append(out, t)
	}
	var word []rune
	var han []rune
	flushWord := func() {
		add(Stem(strings.ToLower(string(word))))
		word = word[:0]
	}
	flushHan := func() {
		if len(han) == 1 || document {
			for _, r := range han {
				add(string(r))
			}
		}
		for i := 0; i+1 < len(han); i++ {
			add(string(han[i : i+2]))
		}
		han = han[:0]
	}
	for _, r := range text {
		switch {
		case cjk(r):
			flushWord()
			han = append(han, r)
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			flushHan()
			word = append(word, r)
		default:
			flushWord()
			flushHan()
		}
	}
	flushWord()
	flushHan()
	return out
}

// Stem folds English plurals to their singular, so leaves finds leave and
// policies finds policy. It's deliberately light: other suffixes (-ing, -ed)
// are left alone, since stripping them wrongly joins unrelated words.
func Stem(w string) string {
	if len(w) <= 3 {
		return w
	}
	for _, r := range w {
		if r < 'a' || r > 'z' {
			return w
		}
	}
	switch {
	case strings.HasSuffix(w, "ies") && len(w) > 4:
		return w[:len(w)-3] + "y"
	case strings.HasSuffix(w, "sses"), strings.HasSuffix(w, "xes"), strings.HasSuffix(w, "ches"), strings.HasSuffix(w, "shes"):
		return w[:len(w)-2]
	case strings.HasSuffix(w, "ss"), strings.HasSuffix(w, "us"), strings.HasSuffix(w, "is"):
		return w
	case strings.HasSuffix(w, "s"):
		return w[:len(w)-1]
	}
	return w
}

// Query is a Postgres tsquery matching any of the question's terms, each
// quoted as a literal lexeme, or "" when it has none.
func Query(question string) string {
	return strings.Join(QueryTerms(question), " | ")
}

func quote(t string) string {
	return "'" + strings.NewReplacer(`\`, `\\`, `'`, `''`).Replace(t) + "'"
}

// Vector is text's terms as a Postgres tsvector literal, cast with ::tsvector.
func Vector(text string) string {
	return VectorWithin(text, 0)
}

// VectorWithin is Vector holding at most max bytes of terms (0 for no bound),
// which keeps a whole long document's terms inside Postgres's tsvector limit;
// the terms of its start are kept.
func VectorWithin(text string, max int) string {
	var b strings.Builder
	for _, t := range Terms(text) {
		q := quote(t)
		if max > 0 && b.Len()+len(q)+1 > max {
			break
		}
		if b.Len() > 0 {
			b.WriteByte(' ')
		}
		b.WriteString(q)
	}
	return b.String()
}

// QueryTerms are a question's terms, each a one-term tsquery literal, for
// counting how many a passage holds.
func QueryTerms(question string) []string {
	terms := questionTerms(question)
	if len(terms) > MaxQueryTerms {
		terms = terms[:MaxQueryTerms]
	}
	for i, t := range terms {
		terms[i] = quote(t)
	}
	return terms
}

// Phrase limits.
const (
	maxPhrases     = 8
	maxPhraseRunes = 100
)

var (
	quoted = regexp.MustCompile(`"([^"]+)"|“([^”]+)”|「([^」]+)」|『([^』]+)』`)
	code   = regexp.MustCompile(`[A-Za-z0-9]+(?:[-_./][A-Za-z0-9]+)*`)
)

// Phrases are the parts of a question that must appear exactly to count as
// exact matches, lowercased: quoted text ("paid leave", “年假”, 「年假」), and
// codes such as KX-4417, A12 or v1.2, which hold a digit and a letter or a
// separator. Search ranks passages holding them first.
func Phrases(question string) []string {
	seen := map[string]bool{}
	var out []string
	add := func(p string) {
		p = strings.ToLower(strings.TrimSpace(p))
		if p == "" || len([]rune(p)) > maxPhraseRunes || seen[p] || len(out) == maxPhrases {
			return
		}
		seen[p] = true
		out = append(out, p)
	}
	for _, m := range quoted.FindAllStringSubmatch(question, -1) {
		for _, g := range m[1:] {
			add(g)
		}
	}
	for _, c := range code.FindAllString(question, -1) {
		if len(c) >= 3 && strings.ContainsAny(c, "0123456789") && strings.ContainsFunc(c, func(r rune) bool { return unicode.IsLetter(r) || strings.ContainsRune("-_./", r) }) {
			add(c)
		}
	}
	return out
}
