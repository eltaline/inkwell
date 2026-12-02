package heading

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
)

// Heading represents a parsed ATX heading with its anchor slug.
type Heading struct {
	Level int    // 1–6
	Title string // raw heading text (without leading #s)
	Slug  string // URL-friendly anchor identifier
}

// TOCEntry is a single entry in a generated table of contents.
type TOCEntry struct {
	Level int
	Title string
	Slug  string
}

// nonAlphanumRe matches sequences of characters that are not letters, digits,
// hyphens, or spaces. Used during slugification.
var nonAlphanumRe = regexp.MustCompile(`[^\p{L}\p{N}\s-]+`)

// multiHyphenRe collapses consecutive hyphens.
var multiHyphenRe = regexp.MustCompile(`-{2,}`)

// Slugify converts a heading title into a URL-friendly anchor string.
// The algorithm mirrors GitHub-flavored markdown anchor generation:
//  1. Strip leading/trailing whitespace.
//  2. Convert to lowercase.
//  3. Remove characters that are not letters, digits, spaces, or hyphens.
//  4. Replace spaces with hyphens.
//  5. Collapse consecutive hyphens.
//  6. Trim leading/trailing hyphens.
func Slugify(title string) string {
	s := strings.TrimSpace(title)
	s = strings.ToLower(s)
	s = nonAlphanumRe.ReplaceAllString(s, "")
	s = strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return '-'
		}
		return r
	}, s)
	s = multiHyphenRe.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	return s
}

// Extract scans markdown text for ATX headings (lines starting with 1–6 '#'
// characters followed by a space) and returns them in document order.
// Headings inside fenced code blocks (```) are ignored.
// Duplicate slugs are disambiguated by appending -1, -2, etc.
func Extract(text string) []Heading {
	lines := strings.Split(text, "\n")
	var headings []Heading
	slugCount := make(map[string]int)
	inCode := false

	for _, line := range lines {
		trimmed := strings.TrimLeft(line, " \t")
		if strings.HasPrefix(trimmed, "```") {
			inCode = !inCode
			continue
		}
		if inCode {
			continue
		}

		level, title := parseATXHeading(trimmed)
		if level == 0 {
			continue
		}

		base := Slugify(title)
		slug := base
		if n, ok := slugCount[base]; ok {
			slug = fmt.Sprintf("%s-%d", base, n)
		}
		slugCount[base]++

		headings = append(headings, Heading{
			Level: level,
			Title: title,
			Slug:  slug,
		})
	}

	return headings
}

// TOC generates a table of contents from the markdown text as a markdown
// bullet list with internal anchor links. Each heading becomes a list item
// indented according to its depth relative to the minimum heading level found.
//
// If minLevel or maxLevel are non-zero they filter headings by level
// (inclusive). Zero means no filtering on that bound.
func TOC(text string, minLevel, maxLevel int) string {
	headings := Extract(text)
	if len(headings) == 0 {
		return ""
	}

	var filtered []Heading
	for _, h := range headings {
		if minLevel > 0 && h.Level < minLevel {
			continue
		}
		if maxLevel > 0 && h.Level > maxLevel {
			continue
		}
		filtered = append(filtered, h)
	}
	if len(filtered) == 0 {
		return ""
	}

	// Determine the minimum level to use as base indentation.
	base := filtered[0].Level
	for _, h := range filtered[1:] {
		if h.Level < base {
			base = h.Level
		}
	}

	var buf strings.Builder
	for _, h := range filtered {
		indent := strings.Repeat("  ", h.Level-base)
		fmt.Fprintf(&buf, "%s- [%s](#%s)\n", indent, h.Title, h.Slug)
	}

	return buf.String()
}

// InjectAnchors rewrites the markdown text so that each ATX heading is
// preceded by an HTML anchor element: <a id="slug"></a>.
// Headings inside fenced code blocks are left untouched.
func InjectAnchors(text string) string {
	lines := strings.Split(text, "\n")
	slugCount := make(map[string]int)
	inCode := false

	var buf strings.Builder
	for i, line := range lines {
		if i > 0 {
			buf.WriteByte('\n')
		}

		trimmed := strings.TrimLeft(line, " \t")
		if strings.HasPrefix(trimmed, "```") {
			inCode = !inCode
			buf.WriteString(line)
			continue
		}
		if inCode {
			buf.WriteString(line)
			continue
		}

		level, title := parseATXHeading(trimmed)
		if level == 0 {
			buf.WriteString(line)
			continue
		}

		base := Slugify(title)
		slug := base
		if n, ok := slugCount[base]; ok {
			slug = fmt.Sprintf("%s-%d", base, n)
		}
		slugCount[base]++

		fmt.Fprintf(&buf, `<a id="%s"></a>`, slug)
		buf.WriteByte('\n')
		buf.WriteString(line)
	}

	return buf.String()
}

// parseATXHeading returns the heading level (1–6) and title text for an ATX
// heading line. Returns (0, "") if the line is not a heading.
func parseATXHeading(trimmed string) (level int, title string) {
	if !strings.HasPrefix(trimmed, "#") {
		return 0, ""
	}
	lvl := 0
	for _, c := range trimmed {
		if c == '#' {
			lvl++
		} else {
			break
		}
	}
	if lvl > 6 {
		return 0, ""
	}
	rest := trimmed[lvl:]
	if len(rest) == 0 {
		// Bare heading like "##" with no text — valid but empty title.
		return lvl, ""
	}
	if rest[0] != ' ' && rest[0] != '\t' {
		return 0, "" // "##text" is not a valid heading
	}
	return lvl, strings.TrimSpace(rest)
}
