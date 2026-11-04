package embed

import (
	"fmt"
	"path"
	"regexp"
	"strings"
)

// embedRe matches the Obsidian-style transclusion syntax: ![[target]]
// where target can be:
//   - "note"          — embed entire note body
//   - "note#heading"  — embed section under heading
//   - "img.png"       — embed image (recognized by file extension)
var embedRe = regexp.MustCompile(`!\[\[([^\]]+)\]\]`)

// imageExtensions lists file extensions treated as images.
var imageExtensions = map[string]bool{
	".png": true, ".jpg": true, ".jpeg": true, ".gif": true,
	".svg": true, ".webp": true, ".bmp": true, ".ico": true,
	".avif": true, ".tiff": true, ".tif": true,
}

// Resolver looks up note content by name. The name is the part before
// an optional "#heading" fragment, exactly as it appears inside ![[…]].
type Resolver interface {
	// ResolveNote returns the markdown body of a note identified by name.
	// If the note does not exist it returns an empty string and a nil error.
	// A non-nil error signals a retrieval failure.
	ResolveNote(name string) (body string, err error)
}

// Options controls transclusion behaviour.
type Options struct {
	// MaxDepth limits recursive transclusion to prevent infinite loops.
	// Zero means no recursion (only top-level embeds are expanded).
	// Negative values are treated as zero.
	MaxDepth int

	// ImagePathPrefix is prepended to image file names when converting
	// ![[img.png]] into standard markdown image syntax. For example,
	// "assets/" turns ![[photo.png]] into ![photo.png](assets/photo.png).
	ImagePathPrefix string
}

// Expand replaces every ![[…]] token in text with the resolved content.
// Note embeds are recursively expanded up to opts.MaxDepth levels.
// Image embeds are converted to standard markdown image syntax.
func Expand(text string, r Resolver, opts Options) (string, error) {
	if opts.MaxDepth < 0 {
		opts.MaxDepth = 0
	}
	seen := make(map[string]bool)
	return expand(text, r, opts, 0, seen)
}

func expand(text string, r Resolver, opts Options, depth int, seen map[string]bool) (string, error) {
	var errs []string

	result := embedRe.ReplaceAllStringFunc(text, func(match string) string {
		sub := embedRe.FindStringSubmatch(match)
		if len(sub) < 2 {
			return match
		}
		target := strings.TrimSpace(sub[1])
		if target == "" {
			return match
		}

		// Image embed: recognised by file extension.
		ext := strings.ToLower(path.Ext(target))
		if imageExtensions[ext] {
			return formatImage(target, opts.ImagePathPrefix)
		}

		// Note embed, possibly with heading fragment.
		name, heading := splitFragment(target)

		// Guard against circular transclusion.
		key := strings.ToLower(name)
		if seen[key] {
			return fmt.Sprintf("<!-- circular embed: %s -->", target)
		}

		body, err := r.ResolveNote(name)
		if err != nil {
			errs = append(errs, fmt.Sprintf("resolve %q: %v", name, err))
			return match
		}
		if body == "" {
			return fmt.Sprintf("<!-- embed not found: %s -->", target)
		}

		if heading != "" {
			body = extractSection(body, heading)
			if body == "" {
				return fmt.Sprintf("<!-- heading not found: %s#%s -->", name, heading)
			}
		}

		// Recurse if allowed.
		if depth < opts.MaxDepth {
			seen[key] = true
			expanded, err := expand(body, r, opts, depth+1, seen)
			delete(seen, key)
			if err != nil {
				errs = append(errs, err.Error())
				return body
			}
			return expanded
		}

		return body
	})

	if len(errs) > 0 {
		return result, fmt.Errorf("embed: %s", strings.Join(errs, "; "))
	}
	return result, nil
}

// splitFragment separates "note#heading" into ("note", "heading").
// If there is no '#', heading is empty.
func splitFragment(target string) (name, heading string) {
	idx := strings.Index(target, "#")
	if idx < 0 {
		return target, ""
	}
	return target[:idx], target[idx+1:]
}

// formatImage converts an image target into standard markdown image syntax.
func formatImage(target, prefix string) string {
	alt := path.Base(target)
	src := prefix + target
	return fmt.Sprintf("![%s](%s)", alt, src)
}

// extractSection returns the content under a given heading (inclusive of
// sub-headings). The match is case-insensitive. The section ends at the
// next heading of equal or higher level, or at the end of the document.
func extractSection(body, heading string) string {
	lines := strings.Split(body, "\n")
	headingLower := strings.ToLower(strings.TrimSpace(heading))

	var startIdx int
	var startLevel int
	found := false

	for i, line := range lines {
		lvl, title := parseHeading(line)
		if lvl == 0 {
			continue
		}
		if !found {
			if strings.ToLower(strings.TrimSpace(title)) == headingLower {
				found = true
				startIdx = i
				startLevel = lvl
			}
			continue
		}
		// Found a heading at equal or higher level — end of section.
		if lvl <= startLevel {
			return strings.Join(lines[startIdx:i], "\n")
		}
	}

	if !found {
		return ""
	}
	return strings.Join(lines[startIdx:], "\n")
}

// parseHeading returns the heading level (1-6) and title text for an ATX
// heading line. Returns (0, "") if the line is not a heading.
func parseHeading(line string) (level int, title string) {
	trimmed := strings.TrimLeft(line, " \t")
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
	if len(rest) > 0 && rest[0] != ' ' && rest[0] != '\t' {
		return 0, "" // "##text" is not a valid heading
	}
	return lvl, strings.TrimSpace(rest)
}
