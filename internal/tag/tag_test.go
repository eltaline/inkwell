package tag

import (
	"reflect"
	"testing"
)

func TestNormalize(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"Go", "go"},
		{"#Go", "go"},
		{"  #TAG  ", "tag"},
		{"nested/tag", "nested/tag"},
		{"A/B/C", "a/b/c"},
		{"a//b", "a/b"},
		{"trailing/", "trailing"},
		{"", ""},
		{"#", ""},
	}
	for _, tt := range tests {
		got := Normalize(tt.input)
		if got != tt.want {
			t.Errorf("Normalize(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestExtractInline(t *testing.T) {
	tests := []struct {
		name string
		body string
		want []string
	}{
		{
			name: "simple tags",
			body: "Hello #world and #go stuff",
			want: []string{"go", "world"},
		},
		{
			name: "nested tag",
			body: "Check #lang/go and #lang/rust",
			want: []string{"lang/go", "lang/rust"},
		},
		{
			name: "tag at line start",
			body: "#first line tag\n#second here",
			want: []string{"first", "second"},
		},
		{
			name: "skip code blocks",
			body: "Real #tag here\n```\n#not-a-tag\n```\nAfter #another",
			want: []string{"another", "tag"},
		},
		{
			name: "dedup",
			body: "#dup and #dup again #DUP",
			want: []string{"dup"},
		},
		{
			name: "no tags",
			body: "Just plain text, no hashtags.",
			want: nil,
		},
		{
			name: "heading not a tag",
			body: "# This is a heading\n\nSome text #real",
			want: []string{"real"},
		},
		{
			name: "kebab and underscore",
			body: "#my-tag #my_tag",
			want: []string{"my-tag", "my_tag"},
		},
		{
			name: "deeply nested",
			body: "#a/b/c/d",
			want: []string{"a/b/c/d"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ExtractInline(tt.body)
			// Sort for stable comparison (ExtractInline preserves order, but
			// we compare sorted for simplicity in tests).
			if len(got) == 0 && len(tt.want) == 0 {
				return
			}
			// Compare as sets.
			gotSet := make(map[string]bool)
			for _, g := range got {
				gotSet[g] = true
			}
			wantSet := make(map[string]bool)
			for _, w := range tt.want {
				wantSet[w] = true
			}
			if !reflect.DeepEqual(gotSet, wantSet) {
				t.Errorf("ExtractInline() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestExpand(t *testing.T) {
	tests := []struct {
		input string
		want  []string
	}{
		{"go", []string{"go"}},
		{"a/b", []string{"a", "a/b"}},
		{"a/b/c", []string{"a", "a/b", "a/b/c"}},
	}
	for _, tt := range tests {
		got := Expand(tt.input)
		if !reflect.DeepEqual(got, tt.want) {
			t.Errorf("Expand(%q) = %v, want %v", tt.input, got, tt.want)
		}
	}
}

func TestMerge(t *testing.T) {
	tests := []struct {
		name string
		fm   []string
		inl  []string
		want []string
	}{
		{
			name: "dedup and sort",
			fm:   []string{"Go", "notes"},
			inl:  []string{"go", "extra"},
			want: []string{"extra", "go", "notes"},
		},
		{
			name: "empty inputs",
			fm:   nil,
			inl:  nil,
			want: nil,
		},
		{
			name: "only frontmatter",
			fm:   []string{"alpha", "beta"},
			inl:  nil,
			want: []string{"alpha", "beta"},
		},
		{
			name: "only inline",
			fm:   nil,
			inl:  []string{"inline"},
			want: []string{"inline"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Merge(tt.fm, tt.inl)
			if len(got) == 0 && len(tt.want) == 0 {
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Merge() = %v, want %v", got, tt.want)
			}
		})
	}
}
