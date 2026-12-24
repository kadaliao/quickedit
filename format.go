package main

import (
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/markdown"
)

// The format of a document, what highlights it and whether it previews as
// Markdown, comes from its name. An untitled document has none, so its
// text tells whether it is Markdown, as when an answer of an AI was pasted
// in it. The status bar's menu chooses another.

// applyPath sets what the file's name tells: its language, and whether it
// is Markdown. A name that tells nothing, as notes.txt, leaves a format
// chosen or detected before the document was saved.
func (v *docView) applyPath(path string) {
	v.path = path
	v.mdDir = filepath.Dir(path)
	if path != "" {
		v.md.LoadImage = markdown.FileImages(v.mdDir)
	}
	if v.binary {
		v.setLanguage(nil, false)
		return
	}
	name := filepath.Base(path)
	lang, md := editor.LanguageFor(name), isMarkdown(name)
	if lang == nil && path != "" {
		lang = languageOfShebang(v.st.Buffer.Snapshot())
	}
	if lang == nil && !md && (v.chosen || v.detected) {
		return
	}
	v.chosen, v.detected = false, false
	v.setLanguage(lang, md)
}

func (v *docView) setLanguage(lang *editor.Language, md bool) {
	v.st.Buffer.SetLanguage(lang)
	v.markdown = md
	if !md {
		v.mode = modeSource
	}
}

// detectFormat finds whether the text of an untitled document is
// Markdown, once it changed. Markdown stays so until the text is deleted:
// it doesn't come and go as it is edited. Markdown pasted in an empty
// document shows its preview, as a Markdown file does when it opens;
// typed, it leaves the editor where it is.
func (v *docView) detectFormat() {
	buf := v.st.Buffer
	ver := buf.Version()
	if v.path != "" || v.binary || ver == v.detectVersion {
		return
	}
	v.detectVersion = ver
	text := head(buf.Snapshot())
	wasBlank := v.blank
	v.blank = strings.TrimSpace(text) == ""
	switch {
	case v.blank:
		if v.detected {
			v.detected = false
			v.setLanguage(nil, false)
		}
	case v.chosen && !v.markdown, v.markdown && !wasBlank:
	case looksMarkdown(text):
		if !v.markdown {
			v.detected = true
			v.setLanguage(editor.LanguageNamed("Markdown"), true)
		}
		if wasBlank {
			v.previewFirst()
		}
	}
}

// previewFirst shows the preview of text that became Markdown, unless
// Markdown opens in its source (the View menu's choice).
func (v *docView) previewFirst() {
	if v.markdown && !settings.markdownSource && v.st.Buffer.Len() > 0 {
		v.mode = modePreview
		v.focusEditor = true
	}
}

// chooseFormat sets the format chosen in the status bar: a language, or
// nil for plain text.
func (v *docView) chooseFormat(lang *editor.Language) {
	v.chosen, v.detected = true, false
	v.setLanguage(lang, lang != nil && lang.Name == "Markdown")
	v.applySettings()
	v.focusEditor = true
	v.previewFirst()
}

// autoFormat goes back to the format of the name, or of the text of an
// untitled document.
func (v *docView) autoFormat() {
	v.chosen, v.detected = false, false
	v.applyPath(v.path)
	v.detectVersion, v.blank = noVersion, false
	v.detectFormat()
	v.applySettings()
	v.focusEditor = true
	v.previewFirst()
}

// noVersion is no version of a buffer.
const noVersion = ^uint64(0)

// formatMenu shows the document's format in the status bar, as a button
// whose menu chooses another.
func (v *docView) formatMenu(c *ui.Context) {
	t := c.Theme()
	lang := v.st.Buffer.Language()
	name := tr("纯文本", "Plain Text")
	if lang != nil {
		name = lang.Name
	}
	b := ui.ButtonBase(c.Key("format")).Label(tr("格式", "Format")+": "+name).Padding(2, 6).Radius(4)
	if b.Hovered() {
		b.Background(t.SurfaceHover)
	}
	b.Children(func() { ui.Text(c, name).FontSize(11).TextColor(t.TextMuted) })
	b.Menu(func(m *ui.Menu) {
		if m.Item(tr("自动", "Automatic")).Radio(!v.chosen).Chosen() {
			v.autoFormat()
		}
		m.Separator()
		item := func(label string, l *editor.Language) {
			if m.Item(label).Radio(v.chosen && lang == l).Chosen() {
				v.chooseFormat(l)
			}
		}
		item(tr("纯文本", "Plain Text"), nil)
		item("Markdown", editor.LanguageNamed("Markdown"))
		m.Separator()
		for _, l := range sortedLanguages() {
			if l.Name != "Markdown" {
				item(l.Name, l)
			}
		}
	})
}

func sortedLanguages() []*editor.Language {
	ls := slices.Clone(editor.Languages())
	slices.SortFunc(ls, func(a, b *editor.Language) int {
		return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	})
	return ls
}

// headSize is how much of a text tells its format: it is read again for
// each letter typed in an untitled document.
const headSize = 16 << 10

// head returns the start of a text, whole lines unless its first is
// longer.
func head(s editor.Snapshot) string {
	if s.Len() <= headSize {
		return s.String()
	}
	text := s.Slice(0, headSize)
	if i := strings.LastIndexByte(text, '\n'); i > 0 {
		text = text[:i]
	}
	return text
}

var (
	headingRE   = regexp.MustCompile(`^ {0,3}(#{1,6})\s+\S`)
	listRE      = regexp.MustCompile(`^\s*(?:[-*+]|\d{1,3}[.)])\s+\S`)
	taskRE      = regexp.MustCompile(`^\s*[-*+]\s+\[[ xX]\]\s+\S`)
	delimiterRE = regexp.MustCompile(`^\s*\|?\s*:?-+:?\s*(?:\|\s*:?-+:?\s*)*\|?\s*$`)
	boldRE      = regexp.MustCompile(`(?:^|[^\w)\]*])\*\*[^\s*](?:[^*]*[^\s*])?\*\*(?:$|[^\w(*])`)
	codeSpanRE  = regexp.MustCompile("`[^`]+`")
	linkRE      = regexp.MustCompile(`\[[^\]]*\]\((?:https?://|mailto:|\.{0,2}/|#)[^)\s]*[^)]*\)|!\[[^\]]*\]\([^)]+\)`)

	// codeRE finds lines of code, whose comments may look like headings,
	// lists or code spans: statements, assignments, calls, comments, and
	// the keys of JSON and YAML.
	codeRE = regexp.MustCompile(`[{};]\s*$` +
		`|^\s*(?://|/\*|\*/|</?[a-zA-Z])` +
		`|^\s*"[^"]*"\s*:` +
		`|^\s*[a-z_][\w.-]*:(?:\s|$)` +
		`|^\s*(?:export\s+)?[A-Za-z_][\w.\[\]]*\s*(?::=|\+=|=)\s*\S` +
		`|^\s*[A-Za-z_][\w.]*\([^)]*\)[,:]?\s*$` +
		`|^\s*(?:import|package|func|def|class|const|let|var|return|public|private|static|fn|elif|else:|fi|done)(?:\s|$)`)
)

// looksMarkdown reports whether text without a name is Markdown. What only
// Markdown has, as a table or a fenced code block, tells it alone; what
// other texts have too, as a list or a line starting with #, tells it
// together with another. Text with much code outside code blocks is code.
func looksMarkdown(text string) bool {
	if strings.HasPrefix(text, "#!") {
		return false
	}
	lines := strings.Split(text, "\n")
	var (
		score                             int
		fence                             string
		levels                            [7]bool
		heading, items, filled, codeLines int
		list, bold, codeSpan, quote       int // 1 once seen
	)
	blank := func(i int) bool { return i < 0 || i >= len(lines) || strings.TrimSpace(lines[i]) == "" }
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if f := fenceOf(trimmed); fence != "" {
			if strings.HasPrefix(f, fence) && f == trimmed {
				fence = ""
				score += 2
			}
			continue
		} else if f != "" {
			fence = f
			continue
		}
		if trimmed == "" {
			continue
		}
		if strings.HasPrefix(line, "@@ -") || strings.HasPrefix(line, "diff --git ") {
			return false
		}
		filled++
		if codeRE.MatchString(line) {
			codeLines++
			continue
		}
		switch {
		case trimmed[0] == '#':
			// A comment is rather followed by the code it is about.
			if m := headingRE.FindStringSubmatch(line); m != nil {
				if n := len(m[1]); blank(i+1) || n > 1 && blank(i-1) {
					levels[n] = true
				}
			}
		case strings.HasPrefix(trimmed, "> "):
			quote = 1
		case taskRE.MatchString(line):
			score += 2
		case listRE.MatchString(line):
			if items++; items > 1 {
				list = 1
			}
		case strings.Contains(line, "|") && delimiterRE.MatchString(line) && i > 0 && strings.Contains(lines[i-1], "|"):
			score += 2
		}
		if strings.Contains(line, "**") && boldRE.MatchString(line) {
			bold = 1
		}
		if strings.Contains(line, "`") && codeSpanRE.MatchString(line) {
			codeSpan = 1
		}
		if strings.Contains(line, "](") && linkRE.MatchString(line) {
			score += 2
		}
	}
	for _, l := range levels {
		if l && heading < 2 {
			heading++
		}
	}
	if codeLines*10 >= max(filled, 1)*3 {
		return false
	}
	if score+heading+list+bold+codeSpan+quote >= 2 {
		return true
	}
	return previewText(text) != text // tables drawn with lines
}

// fenceOf returns the fence a line starts with, without the spaces around
// it, as ``` or ~~~~, or "".
func fenceOf(line string) string {
	for _, ch := range []string{"`", "~"} {
		if n := len(line) - len(strings.TrimLeft(line, ch)); n >= 3 {
			return line[:n]
		}
	}
	return ""
}
