package novel

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/voilelab/epub_toolbox/internal/epub"
	"github.com/voilelab/epub_toolbox/internal/i18n"
)

// Chapter is a title line and the lines below it.
type Chapter struct {
	Title string
	Lines []string
	Head  bool // content before the first title
}

// HeadTitle returns the title of the head chapter.
func HeadTitle() string {
	return i18n.T("開頭（第一個標題前的內容）", "Opening (before the first title)")
}

// Content joins the first limit lines, or all lines if limit <= 0.
func (c Chapter) Content(limit int) string {
	lines := c.Lines
	if limit > 0 && len(lines) > limit {
		lines = lines[:limit]
	}
	return strings.Join(lines, "\n")
}

// Lines splits text at LF, CRLF or CR, optionally dropping blank lines.
func Lines(text string, removeEmpty bool) []string {
	n := max(strings.Count(text, "\n"), strings.Count(text, "\r"))
	out := make([]string, 0, n+1)
	for {
		line, rest, more := strings.Cut(text, "\n")
		if more {
			line = strings.TrimSuffix(line, "\r") // CRLF is a single line break.
		}
		for part := range strings.SplitSeq(line, "\r") {
			if !removeEmpty || strings.TrimSpace(part) != "" {
				out = append(out, part)
			}
		}
		if !more {
			return out
		}
		text = rest
	}
}

// Matcher decides which lines are chapter titles.
type Matcher struct {
	allow []*regexp.Regexp
	block []string
}

// NewMatcher builds a Matcher. A line is a title if it matches one of allow
// from its start and contains none of block.
func NewMatcher(allow, block []string) (*Matcher, error) {
	m := &Matcher{block: block}
	for _, a := range allow {
		re, err := regexp.Compile("^(?:" + a + ")")
		if err != nil {
			return nil, fmt.Errorf(i18n.T("無效的正規表示式 %q：%w", "invalid regex %q: %w"), a, err)
		}
		m.allow = append(m.allow, re)
	}
	return m, nil
}

// IsTitle reports whether line is a chapter title.
func (m *Matcher) IsTitle(line string) bool {
	for _, b := range m.block {
		if strings.Contains(line, b) {
			return false
		}
	}
	for _, re := range m.allow {
		if re.MatchString(line) {
			return true
		}
	}
	return false
}

// Split splits lines into chapters. The first chapter is always the head.
func Split(lines []string, m *Matcher) []Chapter {
	chs := []Chapter{{Title: HeadTitle(), Head: true}}
	for _, l := range lines {
		if m.IsTitle(l) {
			chs = append(chs, Chapter{Title: l})
			continue
		}
		last := &chs[len(chs)-1]
		last.Lines = append(last.Lines, l)
	}
	return chs
}

// RemoveEmpty drops chapters without lines.
func RemoveEmpty(chs []Chapter) []Chapter {
	var out []Chapter
	for _, c := range chs {
		if len(c.Lines) > 0 {
			out = append(out, c)
		}
	}
	return out
}

// Build adds the chapters to b with style s and returns the EPUB.
// The head chapter is skipped unless keepHead.
func Build(b *epub.Book, chs []Chapter, s Style, keepHead bool) ([]byte, error) {
	b.CSS = s.CSS()
	b.WritingMode = s.WritingMode()
	for _, c := range chs {
		title := c.Title
		if c.Head {
			if !keepHead {
				continue
			}
			title = i18n.T("開頭", "Opening")
		}
		b.AddSection(title, "<h1>"+epub.Escape(title)+"</h1>\n"+epub.Paragraphs(c.Lines))
	}
	data, err := b.Bytes()
	if errors.Is(err, epub.ErrEmpty) {
		return nil, errors.New(i18n.T("書中沒有任何內容：請確認章節標題或簡介", "the book has no content: check the chapter titles or the introduction"))
	}
	return data, err
}
