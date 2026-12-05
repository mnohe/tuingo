package tuingo

import (
	"regexp"
	"strings"
	"unicode"

	"github.com/rivo/tview"
)

const reset = "[-:-:BUILDSR]"

// Clean removes terminal controls and Unicode format characters from authored text.
// Newlines and tabs are preserved. It does not interpret terminal escape sequences.
func Clean(s string) string {
	return strings.Map(func(r rune) rune {
		if (unicode.IsControl(r) && r != '\n' && r != '\t') || unicode.In(r, unicode.Cf) {
			return -1
		}
		return r
	}, s)
}

// Literal makes untrusted text safe for a dynamic-color primitive.
func Literal(s string) string { return tview.Escape(Clean(s)) }

var inlineMarkup = regexp.MustCompile("`[^`\n]+`|\\*\\*[^*\n]+\\*\\*|\\*[^*\n]+\\*|_[^_\n]+_")
var documentHeading = regexp.MustCompile(`^[=#]{1,6}\s+(.+)$`)

// Inline renders a small authored markup vocabulary: backticks for code, stars
// for bold, and underscores for italic. All authored segments are escaped.
func Inline(s string) string {
	s = Clean(s)
	var out strings.Builder
	at := 0
	for _, loc := range inlineMarkup.FindAllStringIndex(s, -1) {
		out.WriteString(tview.Escape(s[at:loc[0]]))
		token := s[loc[0]:loc[1]]
		style, trim := "[::b]", 1
		switch {
		case token[0] == '`':
			style = "[#80cbc4]"
		case token[0] == '_':
			style = "[::i]"
		case strings.HasPrefix(token, "**"):
			trim = 2
		}
		out.WriteString(style + tview.Escape(token[trim:len(token)-trim]) + reset)
		at = loc[1]
	}
	out.WriteString(tview.Escape(s[at:]))
	return out.String()
}

// Document is authored text with headings and checked or unchecked list items.
// Its inline markup follows Inline. Ordinary prose wraps in the containing TextBox.
type Document string

// Render formats authored lines without accepting embedded tview tags.
func (d Document) Render(width int) []string {
	var lines []string
	for _, raw := range strings.Split(strings.ReplaceAll(string(d), "\r\n", "\n"), "\n") {
		line := Clean(raw)
		trimmed := strings.TrimSpace(line)
		switch {
		case documentHeading.MatchString(trimmed):
			lines = append(lines, "[::bu]"+Literal(documentHeading.FindStringSubmatch(trimmed)[1])+reset)
		case strings.HasPrefix(trimmed, "- [x] "), strings.HasPrefix(trimmed, "- [X] "), strings.HasPrefix(trimmed, "* [x] "), strings.HasPrefix(trimmed, "* [X] "):
			lines = append(lines, "[#81c784]☑"+reset+" "+Inline(trimmed[6:]))
		case strings.HasPrefix(trimmed, "- [ ] "), strings.HasPrefix(trimmed, "* [ ] "):
			lines = append(lines, "[::d]☐"+reset+" "+Inline(trimmed[6:]))
		default:
			lines = append(lines, Inline(line))
		}
	}
	return lines
}

// Heading starts a titled section with a blank line. The title is literal text.
type Heading string

// Render returns the section heading.
func (h Heading) Render(width int) []string {
	return []string{"", "[::bu]" + Literal(string(h)) + reset}
}

// Field is a label and a literal value. Fields omits empty values.
type Field struct{ Label, Value string }

// Fields renders labeled values with dim labels.
type Fields []Field

// Render returns nonempty fields.
func (f Fields) Render(width int) []string {
	var lines []string
	for _, field := range f {
		if field.Value != "" {
			lines = append(lines, "[::d]"+Literal(field.Label+": ")+reset+Literal(field.Value))
		}
	}
	return lines
}

// BulletList is a list of authored inline text. An empty list shows a dim (none).
type BulletList []string

// Render returns the list's lines.
func (b BulletList) Render(width int) []string {
	if len(b) == 0 {
		return []string{"[::d](none)" + reset}
	}
	lines := make([]string, len(b))
	for i, s := range b {
		lines[i] = "  • " + Inline(s)
	}
	return lines
}

// RecordHeader is a colored badge followed by a bold title. Text is literal;
// foreground and background are trusted tview color names or hex colors.
type RecordHeader struct{ Label, Title, Foreground, Background string }

// Render returns the badge, title and a separating blank line.
func (h RecordHeader) Render(width int) []string {
	return []string{"[" + h.Foreground + ":" + h.Background + ":b] " + Literal(h.Label) + " " + reset + "  [::b]" + Literal(h.Title) + reset, ""}
}
