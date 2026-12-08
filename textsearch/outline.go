package textsearch

import (
	"regexp"
	"strings"
	"unicode"
)

// Heading is a line of a document's text that looks like a section title,
// and the character offset it starts at.
type Heading struct {
	Text   string `json:"text"`
	Offset int    `json:"offset"`
}

// MaxHeadings bounds one document's outline.
const MaxHeadings = 80

// roman is a page number such as II or xiv.
var roman = regexp.MustCompile(`^(?i)[ivxlc]+$`)

var numbered = regexp.MustCompile(`^(#{1,6}\s|\d+(\.\d+)*[.、．\s]|第[一二三四五六七八九十百零〇\d]+[章节條条部篇]|[一二三四五六七八九十]+[、.．]|[（(][一二三四五六七八九十\d]+[)）]|(chapter|section|part|article|appendix)\s)`)

// Headings finds the lines of extracted text that look like section titles,
// since PDFs and Word files reach knowledge as plain text: lines of at most 40
// characters that don't end a sentence and are either numbered (1.2, 第三章, 一、, （二）,
// # Title, Chapter 4) or stand alone between blank lines. Page numbers and
// repeated lines, such as running headers, are left out.
func Headings(text string) []Heading {
	lines := strings.Split(text, "\n")
	out := []Heading{}
	seen := map[string]bool{}
	count := map[string]int{}
	for _, l := range lines {
		count[strings.TrimSpace(l)]++
	}
	offset := 0
	for i, raw := range lines {
		start := offset
		offset += len([]rune(raw)) + 1
		line := strings.TrimSpace(raw)
		n := len([]rune(line))
		if n < 2 || n > 40 || seen[line] || count[line] > 2 || roman.MatchString(line) {
			continue
		}
		last, _ := lastRune(line)
		if strings.ContainsRune("。.!?！？,，;；:：、", last) || !strings.ContainsFunc(line, unicode.IsLetter) {
			continue
		}
		alone := n <= 30 && blank(lines, i-1) && blank(lines, i+1)
		if !alone && !numbered.MatchString(strings.ToLower(line)) {
			continue
		}
		seen[line] = true
		lead := len([]rune(raw)) - len([]rune(strings.TrimLeftFunc(raw, unicode.IsSpace)))
		out = append(out, Heading{Text: line, Offset: start + lead})
		if len(out) == MaxHeadings {
			break
		}
	}
	return out
}

func blank(lines []string, i int) bool {
	return i < 0 || i >= len(lines) || strings.TrimSpace(lines[i]) == ""
}

func lastRune(s string) (rune, bool) {
	r := []rune(s)
	if len(r) == 0 {
		return 0, false
	}
	return r[len(r)-1], true
}
