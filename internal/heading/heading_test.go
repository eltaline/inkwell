package heading

import (
	"strings"
	"testing"
)

func TestSlugify(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"Hello World", "hello-world"},
		{"  Leading and Trailing  ", "leading-and-trailing"},
		{"UPPER CASE", "upper-case"},
		{"Special!@#Characters$%^", "specialcharacters"},
		{"Multiple   Spaces", "multiple-spaces"},
		{"Already-Hyphenated", "already-hyphenated"},
		{"Hyphens---Collapsed", "hyphens-collapsed"},
		{"123 Numbers", "123-numbers"},
		{"", ""},
		{"Привет мир", "привет-мир"},
		{"foo & bar + baz", "foo-bar-baz"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := Slugify(tt.input)
			if got != tt.want {
				t.Errorf("Slugify(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestExtract(t *testing.T) {
	md := `# Introduction

Some text here.

## Getting Started

More text.

### Installation

` + "```" + `
# Not a heading
` + "```" + `

## Usage

#### Deep Heading
`

	headings := Extract(md)
	want := []struct {
		level int
		title string
		slug  string
	}{
		{1, "Introduction", "introduction"},
		{2, "Getting Started", "getting-started"},
		{3, "Installation", "installation"},
		{2, "Usage", "usage"},
		{4, "Deep Heading", "deep-heading"},
	}

	if len(headings) != len(want) {
		t.Fatalf("got %d headings, want %d", len(headings), len(want))
	}

	for i, w := range want {
		h := headings[i]
		if h.Level != w.level {
			t.Errorf("heading[%d].Level = %d, want %d", i, h.Level, w.level)
		}
		if h.Title != w.title {
			t.Errorf("heading[%d].Title = %q, want %q", i, h.Title, w.title)
		}
		if h.Slug != w.slug {
			t.Errorf("heading[%d].Slug = %q, want %q", i, h.Slug, w.slug)
		}
	}
}

func TestExtractDuplicateSlugs(t *testing.T) {
	md := `# Intro
## Intro
### Intro
`
	headings := Extract(md)
	if len(headings) != 3 {
		t.Fatalf("got %d headings, want 3", len(headings))
	}
	if headings[0].Slug != "intro" {
		t.Errorf("first slug = %q, want %q", headings[0].Slug, "intro")
	}
	if headings[1].Slug != "intro-1" {
		t.Errorf("second slug = %q, want %q", headings[1].Slug, "intro-1")
	}
	if headings[2].Slug != "intro-2" {
		t.Errorf("third slug = %q, want %q", headings[2].Slug, "intro-2")
	}
}

func TestTOC(t *testing.T) {
	md := `# Title

## Section One

### Subsection

## Section Two
`

	got := TOC(md, 0, 0)
	lines := strings.Split(strings.TrimRight(got, "\n"), "\n")

	if len(lines) != 4 {
		t.Fatalf("TOC produced %d lines, want 4:\n%s", len(lines), got)
	}
	if lines[0] != "- [Title](#title)" {
		t.Errorf("line 0 = %q", lines[0])
	}
	if lines[1] != "  - [Section One](#section-one)" {
		t.Errorf("line 1 = %q", lines[1])
	}
	if lines[2] != "    - [Subsection](#subsection)" {
		t.Errorf("line 2 = %q", lines[2])
	}
	if lines[3] != "  - [Section Two](#section-two)" {
		t.Errorf("line 3 = %q", lines[3])
	}
}

func TestTOCFiltered(t *testing.T) {
	md := `# Title

## Keep This

### Also Keep

#### Too Deep
`

	got := TOC(md, 2, 3)
	lines := strings.Split(strings.TrimRight(got, "\n"), "\n")

	if len(lines) != 2 {
		t.Fatalf("TOC produced %d lines, want 2:\n%s", len(lines), got)
	}
	if !strings.Contains(lines[0], "Keep This") {
		t.Errorf("line 0 = %q, want Keep This", lines[0])
	}
	if !strings.Contains(lines[1], "Also Keep") {
		t.Errorf("line 1 = %q, want Also Keep", lines[1])
	}
}

func TestTOCEmpty(t *testing.T) {
	got := TOC("No headings here.", 0, 0)
	if got != "" {
		t.Errorf("TOC on headingless text = %q, want empty", got)
	}
}

func TestInjectAnchors(t *testing.T) {
	md := "# Hello\n\nSome text.\n\n## World"
	got := InjectAnchors(md)

	if !strings.Contains(got, `<a id="hello"></a>`) {
		t.Error("missing anchor for Hello")
	}
	if !strings.Contains(got, `<a id="world"></a>`) {
		t.Error("missing anchor for World")
	}
	// The heading line must follow the anchor.
	if !strings.Contains(got, "<a id=\"hello\"></a>\n# Hello") {
		t.Error("anchor not immediately before heading")
	}
}

func TestInjectAnchorsCodeBlock(t *testing.T) {
	md := "```\n# Not a heading\n```\n\n# Real Heading"
	got := InjectAnchors(md)

	if strings.Contains(got, `<a id="not-a-heading"></a>`) {
		t.Error("anchor injected inside code block")
	}
	if !strings.Contains(got, `<a id="real-heading"></a>`) {
		t.Error("missing anchor for real heading")
	}
}

func TestInjectAnchorsDuplicates(t *testing.T) {
	md := "# Same\n\n## Same"
	got := InjectAnchors(md)

	if !strings.Contains(got, `<a id="same"></a>`) {
		t.Error("missing first anchor")
	}
	if !strings.Contains(got, `<a id="same-1"></a>`) {
		t.Error("missing disambiguated anchor")
	}
}

func TestSlugifyEmpty(t *testing.T) {
	if s := Slugify(""); s != "" {
		t.Errorf("Slugify empty = %q, want empty", s)
	}
	if s := Slugify("   "); s != "" {
		t.Errorf("Slugify whitespace = %q, want empty", s)
	}
}

func TestExtractEmptyInput(t *testing.T) {
	headings := Extract("")
	if len(headings) != 0 {
		t.Errorf("Extract empty = %d headings, want 0", len(headings))
	}
}

func TestBareHeading(t *testing.T) {
	headings := Extract("##\n")
	if len(headings) != 1 {
		t.Fatalf("got %d headings, want 1", len(headings))
	}
	if headings[0].Level != 2 {
		t.Errorf("level = %d, want 2", headings[0].Level)
	}
	if headings[0].Title != "" {
		t.Errorf("title = %q, want empty", headings[0].Title)
	}
}
