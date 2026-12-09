package cmd

import (
	"fmt"
	"strings"
	"unicode"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/term"
	"github.com/spf13/cobra"

	"github.com/anton-fuji/dibo/internal/templates"
)

func chooseTemplates(cmd *cobra.Command) ([]string, error) {
	in, out := cmd.InOrStdin(), cmd.OutOrStdout()
	if !isTerminal(in) || !isTerminal(out) {
		return selectTemplates(out, in)
	}

	items, err := templates.Catalog()
	if err != nil {
		return nil, err
	}
	picker := &templatePicker{items: items, matches: items, rows: 10}
	_, err = tea.NewProgram(picker, tea.WithInput(in), tea.WithOutput(out), tea.WithAltScreen()).
		Run()
	if err != nil {
		return nil, fmt.Errorf("select templates: %w", err)
	}
	if !picker.confirmed {
		return nil, nil
	}
	return picker.selected, nil
}

func isTerminal(stream any) bool {
	terminal, ok := stream.(interface{ Fd() uintptr })
	return ok && term.IsTerminal(terminal.Fd())
}

type templatePicker struct {
	items     []templates.Info
	matches   []templates.Info
	query     []rune
	selected  []string
	cursor    int
	rows      int
	confirmed bool
}

func (p *templatePicker) Init() tea.Cmd { return nil }

func (p *templatePicker) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		p.rows = max(1, min(10, msg.Height-5))
	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyEsc, tea.KeyCtrlC:
			return p, tea.Quit
		case tea.KeyEnter:
			if len(p.selected) == 0 && len(p.matches) > 0 {
				p.selected = append(p.selected, p.matches[p.cursor].Name)
			}
			if len(p.selected) > 0 {
				p.confirmed = true
				return p, tea.Quit
			}
		case tea.KeyUp:
			p.cursor = max(0, p.cursor-1)
		case tea.KeyDown:
			p.cursor = min(p.cursor+1, max(0, len(p.matches)-1))
		case tea.KeyTab:
			if len(p.matches) > 0 {
				p.toggle(p.matches[p.cursor].Name)
				p.cursor = min(p.cursor+1, len(p.matches)-1)
			}
		case tea.KeyBackspace:
			if len(p.query) > 0 {
				p.query = p.query[:len(p.query)-1]
				p.filter()
			}
		case tea.KeyRunes, tea.KeySpace:
			for _, r := range msg.Runes {
				if unicode.IsPrint(r) {
					p.query = append(p.query, r)
				}
			}
			p.filter()
		}
	}
	return p, nil
}

func (p *templatePicker) filter() {
	query := strings.ToLower(strings.TrimSpace(string(p.query)))
	p.matches = make([]templates.Info, 0, len(p.items))
	for _, item := range p.items {
		if strings.Contains(strings.ToLower(item.Name), query) {
			p.matches = append(p.matches, item)
		}
	}
	for _, item := range p.items {
		if !strings.Contains(strings.ToLower(item.Name), query) &&
			strings.Contains(strings.ToLower(item.Keywords+" "+item.Description), query) {
			p.matches = append(p.matches, item)
		}
	}
	p.cursor = 0
}

func (p *templatePicker) toggle(name string) {
	for i, selected := range p.selected {
		if name == selected {
			p.selected = append(p.selected[:i], p.selected[i+1:]...)
			return
		}
	}
	p.selected = append(p.selected, name)
}

func (p *templatePicker) View() string {
	if p.confirmed {
		return ""
	}
	var view strings.Builder
	fmt.Fprintf(&view, "Search templates: %s\n", string(p.query))
	if len(p.matches) == 0 {
		fmt.Fprintln(&view, "  No matching templates")
	}
	start := max(0, p.cursor-p.rows+1)
	for i := start; i < min(start+p.rows, len(p.matches)); i++ {
		item := p.matches[i]
		cursor, mark := " ", " "
		if i == p.cursor {
			cursor = ">"
		}
		for _, selected := range p.selected {
			if selected == item.Name {
				mark = "x"
				break
			}
		}
		fmt.Fprintf(&view, "%s [%s] %-8s  %s\n", cursor, mark, item.Name, item.Description)
	}
	if len(p.selected) > 0 {
		fmt.Fprintf(&view, "Selected: %s\n", strings.Join(p.selected, ", "))
	}
	return view.String() + "Up/Down move  Tab select  Enter confirm  Esc cancel"
}
