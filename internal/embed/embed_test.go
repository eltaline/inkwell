package embed

import (
	"errors"
	"strings"
	"testing"
)

// mapResolver is a simple in-memory resolver for tests.
type mapResolver map[string]string

func (m mapResolver) ResolveNote(name string) (string, error) {
	body, ok := m[name]
	if !ok {
		return "", nil
	}
	return body, nil
}

// errResolver always returns an error.
type errResolver struct{}

func (errResolver) ResolveNote(string) (string, error) {
	return "", errors.New("storage failure")
}

func TestExpandNoteEmbed(t *testing.T) {
	r := mapResolver{
		"daily": "Today I did stuff.\n",
	}
	input := "Before\n![[daily]]\nAfter"
	got, err := Expand(input, r, Options{})
	if err != nil {
		t.Fatalf("Expand: %v", err)
	}
	if !strings.Contains(got, "Today I did stuff.") {
		t.Errorf("expected embedded content, got: %q", got)
	}
	if !strings.Contains(got, "Before") || !strings.Contains(got, "After") {
		t.Errorf("surrounding text lost, got: %q", got)
	}
}

func TestExpandNoteNotFound(t *testing.T) {
	r := mapResolver{}
	input := "See ![[missing]]."
	got, err := Expand(input, r, Options{})
	if err != nil {
		t.Fatalf("Expand: %v", err)
	}
	if !strings.Contains(got, "<!-- embed not found: missing -->") {
		t.Errorf("expected not-found comment, got: %q", got)
	}
}

func TestExpandHeadingSection(t *testing.T) {
	r := mapResolver{
		"readme": "# Intro\nHello.\n## Details\nSome details.\n## Other\nOther stuff.\n",
	}
	input := "![[readme#Details]]"
	got, err := Expand(input, r, Options{})
	if err != nil {
		t.Fatalf("Expand: %v", err)
	}
	if !strings.Contains(got, "## Details") {
		t.Errorf("expected heading line, got: %q", got)
	}
	if !strings.Contains(got, "Some details.") {
		t.Errorf("expected section content, got: %q", got)
	}
	if strings.Contains(got, "Other stuff.") {
		t.Errorf("should not contain next section, got: %q", got)
	}
}

func TestExpandHeadingNotFound(t *testing.T) {
	r := mapResolver{
		"readme": "# Intro\nHello.\n",
	}
	input := "![[readme#Nonexistent]]"
	got, err := Expand(input, r, Options{})
	if err != nil {
		t.Fatalf("Expand: %v", err)
	}
	if !strings.Contains(got, "<!-- heading not found: readme#Nonexistent -->") {
		t.Errorf("expected heading-not-found comment, got: %q", got)
	}
}

func TestExpandHeadingCaseInsensitive(t *testing.T) {
	r := mapResolver{
		"doc": "# Setup\nSetup steps.\n## Usage\nUsage info.\n",
	}
	input := "![[doc#setup]]"
	got, err := Expand(input, r, Options{})
	if err != nil {
		t.Fatalf("Expand: %v", err)
	}
	if !strings.Contains(got, "# Setup") {
		t.Errorf("expected heading match (case-insensitive), got: %q", got)
	}
}

func TestExpandImagePNG(t *testing.T) {
	r := mapResolver{}
	input := "Look: ![[photo.png]]"
	got, err := Expand(input, r, Options{ImagePathPrefix: "assets/"})
	if err != nil {
		t.Fatalf("Expand: %v", err)
	}
	if !strings.Contains(got, "![photo.png](assets/photo.png)") {
		t.Errorf("expected markdown image, got: %q", got)
	}
}

func TestExpandImageJPG(t *testing.T) {
	r := mapResolver{}
	input := "![[images/cat.jpg]]"
	got, err := Expand(input, r, Options{})
	if err != nil {
		t.Fatalf("Expand: %v", err)
	}
	if !strings.Contains(got, "![cat.jpg](images/cat.jpg)") {
		t.Errorf("expected markdown image, got: %q", got)
	}
}

func TestExpandImageSVG(t *testing.T) {
	r := mapResolver{}
	input := "![[diagram.svg]]"
	got, err := Expand(input, r, Options{})
	if err != nil {
		t.Fatalf("Expand: %v", err)
	}
	if !strings.Contains(got, "![diagram.svg](diagram.svg)") {
		t.Errorf("expected markdown image, got: %q", got)
	}
}

func TestExpandRecursive(t *testing.T) {
	r := mapResolver{
		"outer": "Start ![[inner]] End",
		"inner": "INNER CONTENT",
	}
	input := "![[outer]]"
	got, err := Expand(input, r, Options{MaxDepth: 2})
	if err != nil {
		t.Fatalf("Expand: %v", err)
	}
	if !strings.Contains(got, "INNER CONTENT") {
		t.Errorf("recursive embed not expanded, got: %q", got)
	}
}

func TestExpandCircularPrevention(t *testing.T) {
	r := mapResolver{
		"a": "See also: ![[b]]",
		"b": "See also: ![[a]]",
	}
	input := "![[a]]"
	got, err := Expand(input, r, Options{MaxDepth: 5})
	if err != nil {
		t.Fatalf("Expand: %v", err)
	}
	if !strings.Contains(got, "<!-- circular embed: a -->") {
		t.Errorf("expected circular embed comment, got: %q", got)
	}
}

func TestExpandNoRecursionAtMaxDepth(t *testing.T) {
	r := mapResolver{
		"outer": "Start ![[inner]] End",
		"inner": "INNER",
	}
	// MaxDepth 0 means no recursion — inner embed stays unexpanded inside outer body.
	input := "![[outer]]"
	got, err := Expand(input, r, Options{MaxDepth: 0})
	if err != nil {
		t.Fatalf("Expand: %v", err)
	}
	if !strings.Contains(got, "![[inner]]") {
		t.Errorf("expected inner embed to remain unexpanded at depth 0, got: %q", got)
	}
}

func TestExpandResolverError(t *testing.T) {
	input := "![[anything]]"
	got, err := Expand(input, errResolver{}, Options{})
	if err == nil {
		t.Fatal("expected error from resolver")
	}
	// Original token is preserved on error.
	if !strings.Contains(got, "![[anything]]") {
		t.Errorf("expected original token preserved, got: %q", got)
	}
}

func TestExpandMultipleEmbeds(t *testing.T) {
	r := mapResolver{
		"a": "AAA",
		"b": "BBB",
	}
	input := "![[a]] and ![[b]]"
	got, err := Expand(input, r, Options{})
	if err != nil {
		t.Fatalf("Expand: %v", err)
	}
	if !strings.Contains(got, "AAA") || !strings.Contains(got, "BBB") {
		t.Errorf("expected both embeds expanded, got: %q", got)
	}
}

func TestExpandPlainText(t *testing.T) {
	input := "No embeds here."
	got, err := Expand(input, mapResolver{}, Options{})
	if err != nil {
		t.Fatalf("Expand: %v", err)
	}
	if got != input {
		t.Errorf("plain text changed: %q", got)
	}
}

func TestSplitFragment(t *testing.T) {
	tests := []struct {
		input   string
		name    string
		heading string
	}{
		{"note", "note", ""},
		{"note#heading", "note", "heading"},
		{"note#multi#hash", "note", "multi#hash"},
		{"#heading", "", "heading"},
	}
	for _, tt := range tests {
		name, heading := splitFragment(tt.input)
		if name != tt.name || heading != tt.heading {
			t.Errorf("splitFragment(%q) = (%q, %q), want (%q, %q)",
				tt.input, name, heading, tt.name, tt.heading)
		}
	}
}

func TestExtractSection(t *testing.T) {
	body := "# Top\nIntro.\n## Section A\nContent A.\n### Sub A1\nSub content.\n## Section B\nContent B.\n"

	tests := []struct {
		heading  string
		contains []string
		excludes []string
	}{
		{
			heading:  "Section A",
			contains: []string{"## Section A", "Content A.", "### Sub A1", "Sub content."},
			excludes: []string{"Content B."},
		},
		{
			heading:  "Sub A1",
			contains: []string{"### Sub A1", "Sub content."},
			excludes: []string{"Content A.", "Content B."},
		},
		{
			heading:  "Top",
			contains: []string{"# Top", "Intro.", "Content A.", "Content B."},
			excludes: []string{},
		},
	}

	for _, tt := range tests {
		result := extractSection(body, tt.heading)
		for _, c := range tt.contains {
			if !strings.Contains(result, c) {
				t.Errorf("extractSection(%q): missing %q in %q", tt.heading, c, result)
			}
		}
		for _, e := range tt.excludes {
			if strings.Contains(result, e) {
				t.Errorf("extractSection(%q): unexpected %q in %q", tt.heading, e, result)
			}
		}
	}
}

func TestExtractSectionNotFound(t *testing.T) {
	body := "# Intro\nHello.\n"
	result := extractSection(body, "Nonexistent")
	if result != "" {
		t.Errorf("expected empty, got: %q", result)
	}
}

func TestParseHeading(t *testing.T) {
	tests := []struct {
		line  string
		level int
		title string
	}{
		{"# Title", 1, "Title"},
		{"## Sub", 2, "Sub"},
		{"### Deep heading", 3, "Deep heading"},
		{"###### H6", 6, "H6"},
		{"####### Too deep", 0, ""},
		{"Not a heading", 0, ""},
		{"##NoSpace", 0, ""},
		{"  ## Indented", 2, "Indented"},
	}
	for _, tt := range tests {
		lvl, title := parseHeading(tt.line)
		if lvl != tt.level || title != tt.title {
			t.Errorf("parseHeading(%q) = (%d, %q), want (%d, %q)",
				tt.line, lvl, title, tt.level, tt.title)
		}
	}
}

func TestExpandHeadingSectionUntilEOF(t *testing.T) {
	r := mapResolver{
		"doc": "# First\nFirst content.\n## Last\nLast content.\n",
	}
	input := "![[doc#Last]]"
	got, err := Expand(input, r, Options{})
	if err != nil {
		t.Fatalf("Expand: %v", err)
	}
	if !strings.Contains(got, "Last content.") {
		t.Errorf("expected last section content, got: %q", got)
	}
}

func TestExpandNegativeMaxDepth(t *testing.T) {
	r := mapResolver{"a": "text"}
	input := "![[a]]"
	got, err := Expand(input, r, Options{MaxDepth: -1})
	if err != nil {
		t.Fatalf("Expand: %v", err)
	}
	if !strings.Contains(got, "text") {
		t.Errorf("expected content expanded at depth 0, got: %q", got)
	}
}
