package tag

import (
	"regexp"
	"sort"
	"strings"
)

// tagRe matches inline hashtags like #tag, #nested/tag, #kebab-case, #under_score.
// A tag must be preceded by whitespace or appear at the start of a line.
// It must not appear inside a markdown heading (# Heading).
var tagRe = regexp.MustCompile(`(?:^|[ \t])#([a-zA-Z0-9][a-zA-Z0-9_/\-]*)`)

// Normalize lowercases the tag, trims whitespace and leading '#', and
// collapses duplicate slashes.
func Normalize(tag string) string {
	tag = strings.TrimSpace(tag)
	tag = strings.TrimPrefix(tag, "#")
	tag = strings.ToLower(tag)
	// Collapse duplicate slashes and trim trailing slash.
	parts := strings.Split(tag, "/")
	var clean []string
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			clean = append(clean, p)
		}
	}
	return strings.Join(clean, "/")
}

// ExtractInline scans a markdown body for inline #tag references and returns
// them normalized. Code blocks (fenced with ```) are skipped.
func ExtractInline(body string) []string {
	// Strip fenced code blocks to avoid matching tags inside them.
	stripped := stripCodeBlocks(body)

	seen := make(map[string]bool)
	var tags []string

	for _, line := range strings.Split(stripped, "\n") {
		// Skip markdown headings (lines starting with one or more #).
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "#") && !strings.HasPrefix(trimmed, "##") {
			// Could be a heading like "# Title" — but we need to be careful:
			// only skip if the first # sequence is followed by a space (heading)
			// and there's no word char right after # (which would be a tag).
			// Actually, let's check more carefully.
		}

		// Prepend a space so the regex can match tags at start of line.
		matches := tagRe.FindAllStringSubmatch(" "+line, -1)
		for _, m := range matches {
			normalized := Normalize(m[1])
			if normalized == "" {
				continue
			}
			if !seen[normalized] {
				seen[normalized] = true
				tags = append(tags, normalized)
			}
		}
	}

	return tags
}

// Expand returns the tag itself plus all its ancestor segments.
// For example, "a/b/c" expands to ["a", "a/b", "a/b/c"].
func Expand(tag string) []string {
	parts := strings.Split(tag, "/")
	result := make([]string, 0, len(parts))
	for i := range parts {
		result = append(result, strings.Join(parts[:i+1], "/"))
	}
	return result
}

// Merge combines frontmatter tags and inline tags, normalizes, deduplicates,
// and returns a sorted slice.
func Merge(frontmatter, inline []string) []string {
	seen := make(map[string]bool)
	var result []string

	add := func(tags []string) {
		for _, t := range tags {
			n := Normalize(t)
			if n == "" {
				continue
			}
			if !seen[n] {
				seen[n] = true
				result = append(result, n)
			}
		}
	}

	add(frontmatter)
	add(inline)
	sort.Strings(result)
	return result
}

// stripCodeBlocks removes fenced code blocks (``` ... ```) from text,
// replacing them with empty lines to preserve line structure.
func stripCodeBlocks(text string) string {
	var out strings.Builder
	lines := strings.Split(text, "\n")
	inBlock := false

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "```") {
			inBlock = !inBlock
			out.WriteByte('\n')
			continue
		}
		if inBlock {
			out.WriteByte('\n')
		} else {
			out.WriteString(line)
			out.WriteByte('\n')
		}
	}

	return out.String()
}
