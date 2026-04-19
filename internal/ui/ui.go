package ui

import (
	"fmt"
	"strings"

	"dicomshow/internal/model"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	"github.com/charmbracelet/lipgloss"
)

type App struct {
	rows         []model.Row
	summary      model.Summary
	noColor      bool
	wrap         bool
	searchMode   bool
	searchInput  textinput.Model
	query        string
	matches      []int
	activeMatch  int
	viewport     viewport.Model
	width        int
	height       int
	ready        bool
	status       string
}

func New(rows []model.Row, summary model.Summary, noColor bool) App {
	ti := textinput.New()
	ti.Placeholder = "search..."
	ti.Prompt = "/"
	ti.CharLimit = 128
	return App{
		rows:        rows,
		summary:     summary,
		noColor:     noColor,
		searchInput: ti,
	}
}

func (a App) Init() tea.Cmd { return nil }

func (a App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		a.width = msg.Width
		a.height = msg.Height
		head := 4
		foot := 2
		vh := msg.Height - head - foot
		if vh < 3 {
			vh = 3
		}
		a.viewport = viewport.New(msg.Width, vh)
		a.viewport.SetContent(a.renderRows())
		a.ready = true
		return a, nil
	case tea.KeyMsg:
		if a.searchMode {
			switch msg.String() {
			case "esc":
				a.searchMode = false
				a.searchInput.Blur()
				return a, nil
			case "enter":
				a.query = strings.TrimSpace(a.searchInput.Value())
				a.rebuildMatches()
				a.searchMode = false
				a.searchInput.Blur()
				return a, nil
			}
			var cmd tea.Cmd
			a.searchInput, cmd = a.searchInput.Update(msg)
			return a, cmd
		}

		switch msg.String() {
		case "ctrl+c", "q":
			return a, tea.Quit
		case "/":
			a.searchMode = true
			a.searchInput.SetValue(a.query)
			a.searchInput.Focus()
			return a, textinput.Blink
		case "n":
			a.jumpMatch(1)
			return a, nil
		case "N":
			a.jumpMatch(-1)
			return a, nil
		case "w":
			a.wrap = !a.wrap
			a.viewport.SetContent(a.renderRows())
			return a, nil
		}
	}

	if !a.searchMode && a.ready {
		var cmd tea.Cmd
		a.viewport, cmd = a.viewport.Update(msg)
		return a, cmd
	}
	return a, nil
}

func (a App) View() string {
	if !a.ready {
		return "loading..."
	}
	header := a.renderHeader()
	footer := a.renderFooter()
	if a.searchMode {
		return header + "\n" + a.viewport.View() + "\n" + a.searchInput.View() + "\n" + footer
	}
	return header + "\n" + a.viewport.View() + "\n" + footer
}

func (a *App) rebuildMatches() {
	a.matches = a.matches[:0]
	if a.query == "" {
		a.activeMatch = 0
		a.viewport.SetContent(a.renderRows())
		return
	}
	q := strings.ToLower(a.query)
	for i, r := range a.rows {
		if strings.Contains(strings.ToLower(r.Raw), q) {
			a.matches = append(a.matches, i)
		}
	}
	a.activeMatch = 0
	if len(a.matches) > 0 {
		a.viewport.SetYOffset(a.matches[0])
		a.status = fmt.Sprintf("%d matches", len(a.matches))
	} else {
		a.status = "no matches"
	}
	a.viewport.SetContent(a.renderRows())
}

func (a *App) jumpMatch(step int) {
	if len(a.matches) == 0 {
		return
	}
	a.activeMatch = (a.activeMatch + step + len(a.matches)) % len(a.matches)
	line := a.matches[a.activeMatch]
	a.viewport.SetYOffset(line)
	a.status = fmt.Sprintf("match %d/%d", a.activeMatch+1, len(a.matches))
	a.viewport.SetContent(a.renderRows())
}

func (a App) renderHeader() string {
	top := fmt.Sprintf("%s  %s", a.summary.FilePath, fallback(a.summary.TransferSyntax, "TransferSyntax: n/a"))
	meta := fmt.Sprintf("SOP:%s  Patient:%s (%s)  Study:%s  Modality:%s",
		fallback(a.summary.SOPClass, "n/a"),
		fallback(a.summary.PatientName, "n/a"),
		fallback(a.summary.PatientID, "n/a"),
		fallback(a.summary.StudyDate, "n/a"),
		fallback(a.summary.Modality, "n/a"),
	)
	if a.noColor {
		return top + "\n" + meta
	}
	return lipgloss.NewStyle().Bold(true).Render(top) + "\n" + lipgloss.NewStyle().Foreground(lipgloss.Color("245")).Render(meta)
}

func (a App) renderFooter() string {
	help := "q quit • / search • n/N next/prev • w wrap"
	if a.status != "" {
		help = help + " • " + a.status
	}
	if a.noColor {
		return help
	}
	return lipgloss.NewStyle().Foreground(lipgloss.Color("241")).Render(help)
}

func (a App) renderRows() string {
	lines := make([]string, 0, len(a.rows))
	for i, r := range a.rows {
		line := a.renderRow(r)
		line = a.decorateMatches(line, i)
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n")
}

func (a App) renderRow(r model.Row) string {
	indent := strings.Repeat("  ", r.Depth)
	if r.Kind == model.KindComment || r.Kind == model.KindRaw {
		return indent + r.Value
	}
	tag := padRight("("+r.Tag+")", 12)
	vr := padRight(r.VR, 4)
	length := padLeft(r.Length, 4)
	vm := padLeft(r.VM, 2)
	value := r.Value
	if r.Empty && !a.noColor {
		value = lipgloss.NewStyle().Foreground(lipgloss.Color("240")).Render(value)
	}

	if a.noColor {
		return fmt.Sprintf("%s%s %s %s #%s,%s %s", indent, tag, vr, value, length, vm, r.Keyword)
	}
	tagStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("110"))
	vrStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("246"))
	keyStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("252"))
	if r.Private {
		tagStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("203"))
	}
	if r.Kind == model.KindPixel {
		value = lipgloss.NewStyle().Foreground(lipgloss.Color("214")).Bold(true).Render(value)
	}
	return fmt.Sprintf("%s%s %s %s #%s,%s %s",
		indent,
		tagStyle.Render(tag),
		vrStyle.Render(vr),
		value,
		length,
		vm,
		keyStyle.Render(r.Keyword),
	)
}

func (a App) decorateMatches(line string, rowIdx int) string {
	if a.query == "" {
		return line
	}
	active := len(a.matches) > 0 && a.matches[a.activeMatch] == rowIdx
	lower := strings.ToLower(line)
	queryLower := strings.ToLower(a.query)
	pos := strings.Index(lower, queryLower)
	if pos < 0 {
		return line
	}
	matched := line[pos : pos+len(a.query)]
	style := lipgloss.NewStyle().Underline(true)
	if active {
		style = style.Bold(true).Foreground(lipgloss.Color("226"))
	}
	if a.noColor && active {
		return line[:pos] + "[" + matched + "]" + line[pos+len(a.query):]
	}
	return line[:pos] + style.Render(matched) + line[pos+len(a.query):]
}

func fallback(v, d string) string {
	if strings.TrimSpace(v) == "" {
		return d
	}
	return v
}

func padRight(s string, n int) string {
	if len(s) >= n {
		return s
	}
	return s + strings.Repeat(" ", n-len(s))
}

func padLeft(s string, n int) string {
	if len(s) >= n {
		return s
	}
	return strings.Repeat(" ", n-len(s)) + s
}
