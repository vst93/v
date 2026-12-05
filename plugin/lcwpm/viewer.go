package plugin_lcwpm

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"slices"
	"strings"

	"github.com/charmbracelet/bubbles/cursor"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"golang.org/x/term"

	"v/internal/theme"
)

type probeUpdate struct {
	model  *ResolvedModel
	result probeResult
}

type picker struct {
	models, shown             []*ResolvedModel
	current, first            int
	width, height             int
	search                    textinput.Model
	lang                      language
	accent, muted, highlight  lipgloss.Style
	selected, confirm, active *ResolvedModel
	choices                   []thinkingChoice
	thinking, thinkingFirst   int
	requestedThinking         string
	ctx                       context.Context
	cancelProbe               context.CancelFunc
	notice                    string
	finished                  bool
}

func chooseModel(models []*ResolvedModel, prefs preferences, thinking string) (*ResolvedModel, string, language, error) {
	theme.Init(true)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	ui := newPicker(ctx, models, prefs)
	ui.requestedThinking = thinking
	result, err := tea.NewProgram(ui, tea.WithMouseCellMotion()).Run()
	if err != nil {
		return nil, "", ui.lang, fmt.Errorf("%s: %w", ui.lang.text("model picker", "模型选择器"), err)
	}
	choice := result.(*picker)
	if !choice.finished || choice.selected == nil {
		return nil, "", choice.lang, nil
	}
	return choice.selected, choice.choices[choice.thinking].level, choice.lang, nil
}

func newPicker(ctx context.Context, models []*ResolvedModel, prefs preferences) *picker {
	width, height, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil {
		width, height = 80, 24
	}
	ui := &picker{
		models: models, lang: prefs.lang, width: width, height: height, ctx: ctx,
		search: textinput.New(), accent: lipgloss.NewStyle().Bold(true),
		muted: lipgloss.NewStyle(), highlight: lipgloss.NewStyle().Reverse(true),
	}
	palette := theme.Current()
	if _, noColor := os.LookupEnv("NO_COLOR"); !noColor && os.Getenv("TERM") != "dumb" {
		ui.accent = ui.accent.Foreground(lipgloss.Color(theme.Hex(palette.Accent)))
		ui.muted = ui.muted.Foreground(lipgloss.Color(theme.Hex(palette.TextDim)))
	}
	ui.search.Cursor.SetMode(cursor.CursorStatic)
	ui.search.Focus()
	ui.search.PromptStyle, ui.search.PlaceholderStyle = ui.accent, ui.muted
	ui.search.CharLimit = 256
	ui.setSearchLabel()
	var preferred *ResolvedModel
	for _, m := range models {
		if m.launchable() && m.ID.String() == prefs.lastModel {
			preferred = m
			break
		}
	}
	ui.filter(preferred)
	return ui
}

func (ui *picker) Init() tea.Cmd { return nil }

func (ui *picker) setSearchLabel() {
	ui.search.Prompt = ui.lang.text("Search  ", "搜索  ")
	ui.search.Width = max(1, ui.lineWidth()-ansi.StringWidth(ui.search.Prompt)-1)
	ui.search.Placeholder = ui.lang.text("Provider or model", "供应商或模型")
}

func (ui *picker) lineWidth() int { return max(1, min(84, ui.width-1)) }

func (ui *picker) rowCount() int { return max(1, min(7, ui.height-3)) }

func (ui *picker) currentModel() *ResolvedModel {
	if len(ui.shown) > 0 {
		return ui.shown[ui.current]
	}
	return nil
}

func (ui *picker) setCurrent(index int) {
	ui.current = index
	ui.confirm = nil
	if index < ui.first {
		ui.first = index
	}
	if index >= ui.first+ui.rowCount() {
		ui.first = index - ui.rowCount() + 1
	}
	ui.first = min(ui.first, max(0, len(ui.shown)-ui.rowCount()))
}

func (ui *picker) move(step int) {
	if n := len(ui.shown); n != 0 {
		ui.setCurrent((ui.current + step + n) % n)
	}
}

func (ui *picker) filter(preferred *ResolvedModel) {
	ui.shown = matchingModels(ui.models, ui.search.Value())
	ui.first = 0
	ui.setCurrent(max(0, slices.Index(ui.shown, preferred)))
}

func (ui *picker) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		ui.width, ui.height = msg.Width, msg.Height
		ui.setSearchLabel()
		ui.setCurrent(ui.current)
		if ui.choices != nil {
			ui.moveThinking(0)
		}
		return ui, nil
	case tea.MouseMsg:
		switch msg.Button {
		case tea.MouseButtonWheelUp:
			ui.moveSelection(-1)
		case tea.MouseButtonWheelDown:
			ui.moveSelection(1)
		}
		return ui, nil
	case probeUpdate:
		ui.cancelProbe()
		ui.cancelProbe, ui.active = nil, nil
		preferred := ui.currentModel()
		msg.model.probe = msg.result
		sortModels(ui.models)
		ui.filter(preferred)
		return ui, nil
	case tea.KeyMsg:
		ui.notice = ""
		switch msg.Type {
		case tea.KeyCtrlC:
			ui.selected = nil
			ui.finished = true
			return ui, tea.Quit
		case tea.KeyEsc:
			if ui.choices != nil {
				ui.selected, ui.choices = nil, nil
				return ui, nil
			}
			if ui.active != nil {
				ui.cancelProbe()
				return ui, nil
			}
			ui.finished = true
			return ui, tea.Quit
		case tea.KeyUp:
			ui.moveSelection(-1)
			return ui, nil
		case tea.KeyDown:
			ui.moveSelection(1)
			return ui, nil
		case tea.KeyCtrlU:
			if ui.choices == nil {
				ui.search.Reset()
				ui.filter(nil)
			}
			return ui, nil
		case tea.KeyCtrlL:
			ui.toggleLanguage()
			return ui, nil
		case tea.KeyEnter:
			if ui.choices != nil {
				ui.finished = true
				return ui, tea.Quit
			}
			if m := ui.currentModel(); ui.active == nil && m != nil && m.launchable() {
				ui.selected = m
				ui.choices = thinkingChoices(m)
				ui.thinking, ui.thinkingFirst = 0, 0
				index := slices.IndexFunc(ui.choices, func(choice thinkingChoice) bool {
					return choice.level == ui.requestedThinking
				})
				if index >= 0 {
					ui.moveThinking(index)
				} else {
					_, warning := mappedThinking(m, ui.requestedThinking)
					ui.notice = ui.lang.diagnostic(warning)
				}
			}
			return ui, nil
		case tea.KeyCtrlP:
			if ui.choices == nil {
				return ui, ui.startProbe()
			}
		}
		if ui.choices != nil {
			return ui, nil
		}
	}
	before := ui.search.Value()
	var cmd tea.Cmd
	ui.search, cmd = ui.search.Update(msg)
	if ui.search.Value() != before {
		ui.filter(nil)
	}
	return ui, cmd
}

func (ui *picker) moveSelection(step int) {
	if ui.choices != nil {
		ui.moveThinking(step)
		return
	}
	ui.move(step)
}

func (ui *picker) moveThinking(step int) {
	count := len(ui.choices)
	ui.thinking = (ui.thinking + step + count) % count
	ui.thinkingFirst = min(ui.thinking, max(ui.thinkingFirst, ui.thinking-ui.rowCount()+1))
	ui.thinkingFirst = min(ui.thinkingFirst, max(0, count-ui.rowCount()))
}

func (ui *picker) toggleLanguage() {
	if ui.lang == english {
		ui.lang = chinese
	} else {
		ui.lang = english
	}
	ui.setSearchLabel()
	if err := saveLanguage(ui.lang); err != nil {
		ui.notice = fmt.Sprintf("%s: %v", ui.lang.text("Could not save language", "无法保存语言"), err)
	}
}

func (ui *picker) startProbe() tea.Cmd {
	m := ui.currentModel()
	if ui.active != nil || m == nil || !m.canProbe() {
		return nil
	}
	if ui.confirm != m {
		ui.confirm = m
		return nil
	}
	ctx, cancel := context.WithCancel(ui.ctx)
	ui.active, ui.cancelProbe, ui.confirm = m, cancel, nil
	return func() tea.Msg {
		return probeUpdate{model: m, result: probeResponses(ctx, m)}
	}
}

func (ui *picker) View() string {
	if ui.finished {
		return ""
	}
	if ui.choices != nil {
		return ui.thinkingView()
	}
	lines := []string{ui.search.View()}
	end := min(len(ui.shown), ui.first+ui.rowCount())
	for i := ui.first; i < end; i++ {
		lines = append(lines, ui.modelRow(ui.shown[i], i == ui.current))
	}
	if ui.height >= 3 {
		lines = append(lines, ui.muted.Render(ui.clip(ui.detail())))
	}
	if ui.height >= 4 {
		keys := ui.lang.text("↑↓ Move   ↵ Select   Esc Exit   Ctrl+L 中文",
			"↑↓ 移动   ↵ 选择   Esc 退出   Ctrl+L English")
		if ui.lineWidth() < 50 {
			keys = "↑↓  ↵  Esc  Ctrl+L " + ui.lang.text("中文", "EN")
		}
		lines = append(lines, ui.muted.Render(ui.clip(keys)))
	}
	return strings.Join(lines, "\n")
}

func (ui *picker) thinkingView() string {
	title := ui.lang.text("Thinking  ", "思考深度  ") + ui.selected.ID.String()
	lines := []string{ui.accent.Render(ui.clip(title))}
	end := min(len(ui.choices), ui.thinkingFirst+ui.rowCount())
	for i := ui.thinkingFirst; i < end; i++ {
		choice := ui.choices[i]
		label := ui.lang.text("Codex default", "Codex 默认")
		if choice.level != "" {
			label = ui.lang.thinkingLabel(choice.level)
			if choice.effort != choice.level {
				label += " → " + choice.effort
			}
		}
		line := ui.clip("  " + label)
		if i == ui.thinking {
			line = ui.highlight.Render(ui.clip("› " + label))
		}
		lines = append(lines, line)
	}
	if ui.height >= 4 && ui.notice != "" {
		lines = append(lines, ui.muted.Render(ui.clip(safeText(ui.notice))))
	}
	if ui.height >= 3 {
		keys := ui.lang.text("↑↓ Move   ↵ Launch   Esc Back   Ctrl+L 中文",
			"↑↓ 移动   ↵ 启动   Esc 返回   Ctrl+L English")
		lines = append(lines, ui.muted.Render(ui.clip(keys)))
	}
	return strings.Join(lines, "\n")
}

func (ui *picker) modelRow(m *ResolvedModel, current bool) string {
	marker := "  "
	if current {
		marker = "› "
	}
	label := m.ID.String()
	if m.Name.Value != m.ID.Model && m.Name.Value != "" {
		label = safeText(m.ID.Provider) + " / " + m.Name.Value
	}
	state := ""
	if !m.launchable() {
		state = ui.lang.text("  (unavailable)", "  （不可用）")
		if m.canProbe() {
			state = ui.lang.text("  (probe)", "  （可探测）")
		}
	}
	if len(state) > 0 && ansi.StringWidth(state)+len(marker) >= ui.lineWidth() {
		state = ""
	}
	line := marker + ansi.Truncate(label, max(1, ui.lineWidth()-ansi.StringWidth(state)-2), "…") + state
	switch {
	case current:
		return ui.highlight.Render(ui.clip(line))
	case !m.launchable():
		return ui.muted.Render(ui.clip(line))
	default:
		return ui.clip(line)
	}
}

func (ui *picker) clip(text string) string {
	return ansi.Truncate(text, ui.lineWidth(), "…")
}

func (ui *picker) detail() string {
	if ui.notice != "" {
		return safeText(ui.notice)
	}
	switch {
	case ui.active != nil:
		return ui.lang.text("Probing Responses · Esc cancels", "正在探测 Responses · Esc 取消")
	case ui.confirm != nil:
		endpoint, _ := url.Parse(ui.confirm.BaseURL.Value)
		return fmt.Sprintf(ui.lang.text("Ctrl+P confirms (may cost) · %s", "Ctrl+P 确认探测（可能收费）· %s"), endpoint.Host)
	}
	m := ui.currentModel()
	if m == nil {
		return ui.lang.text("No matches · Ctrl+U clears search", "无匹配结果 · Ctrl+U 清空搜索")
	}
	protocol := m.API.Value
	if protocol == "" {
		protocol = ui.lang.text("unknown protocol", "协议未知")
	}
	if m.canProbe() && m.probe == "" {
		return ui.lang.text("Ctrl+P probes Responses · ", "Ctrl+P 探测 Responses · ") + protocol
	}
	if !m.launchable() || m.probe != "" {
		return m.pickerStatus(ui.lang) + " · " + protocol
	}
	if len(m.warnings) > 0 {
		return protocol + " · " + ui.lang.diagnostic(m.warnings[0])
	}
	if m.Name.Value != m.ID.Model {
		return protocol + " · " + m.ID.Model
	}
	return protocol
}

func interactiveTerminal() bool {
	return term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stdout.Fd()))
}

func matchingModels(models []*ResolvedModel, query string) []*ResolvedModel {
	terms := strings.Fields(strings.ToLower(query))
	var shown []*ResolvedModel
	for _, m := range models {
		label := strings.ToLower(m.ID.String() + " " + m.Name.Value)
		if !slices.ContainsFunc(terms, func(term string) bool { return !strings.Contains(label, term) }) {
			shown = append(shown, m)
		}
	}
	return shown
}
