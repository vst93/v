package plugin_lcwpm

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"

	"v/internal/helputil"
)

type LCWPM struct {
	name, version, description, command, author string
	args                                        map[string]string
}

func (p *LCWPM) Init() error {
	p.name = "LCWPM"
	p.version = "1.1"
	p.description = "Pick a Pi model and launch native Codex"
	p.command = "lcwpm"
	p.author = "v"
	p.args = map[string]string{"--config PATH": "Read a specific Pi models.json", "list": "List models", "doctor": "Diagnose local setup"}
	return nil
}

func (p *LCWPM) Stop() error                { return nil }
func (p *LCWPM) GetName() string            { return p.name }
func (p *LCWPM) GetVersion() string         { return p.version }
func (p *LCWPM) GetDescription() string     { return p.description }
func (p *LCWPM) GetCommand() string         { return p.command }
func (p *LCWPM) GetAliases() []string       { return []string{"lc"} }
func (p *LCWPM) GetArgs() map[string]string { return p.args }
func (p *LCWPM) GetAuthor() string          { return p.author }

type commandLine struct {
	config, command, lang, thinking string
	passthrough                     []string
}

func parseCommand(args []string) (commandLine, error) {
	var options commandLine
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--":
			if options.command == "" || options.command == "list" || options.command == "doctor" {
				return options, errors.New("Codex arguments require an explicit provider/model")
			}
			options.passthrough = args[i+1:]
			return options, nil
		case arg == "-h" || arg == "-help" || arg == "--help":
			options.command = "help"
			return options, nil
		case arg == "--lang" || arg == "--thinking":
			i++
			if i == len(args) {
				return options, fmt.Errorf("%s requires a value", arg)
			}
			if arg == "--lang" {
				if args[i] != string(english) && args[i] != string(chinese) {
					return options, errors.New("--lang expects en or zh")
				}
				options.lang = args[i]
			} else {
				if !slices.Contains(thinkingLevels, args[i]) {
					return options, errors.New("--thinking expects off, minimal, low, medium, high, xhigh or max")
				}
				options.thinking = args[i]
			}
		case arg == "--config" || strings.HasPrefix(arg, "--config="):
			_, path, attached := strings.Cut(arg, "=")
			if !attached && i+1 < len(args) {
				i++
				path = args[i]
			}
			if path == "" || path == "--" {
				return options, errors.New("--config requires a file path")
			}
			if options.config != "" {
				return options, errors.New("--config may only be supplied once")
			}
			options.config = path
		case strings.HasPrefix(arg, "-") || options.command != "":
			return options, errors.New("invalid lcwpm arguments; run v lc -h")
		default:
			options.command = arg
		}
	}
	return options, nil
}

func (p *LCWPM) Run(args []string) error {
	options, err := parseCommand(args)
	if err != nil {
		return err
	}
	prefs, prefsErr := loadPreferences()
	if options.lang != "" {
		prefs.lang = language(options.lang)
		if err := saveLanguage(prefs.lang); err != nil {
			return fmt.Errorf("%s: %w", prefs.lang.text("save language", "保存语言"), err)
		}
	} else if prefsErr != nil {
		fmt.Fprintf(os.Stderr, "Read lcwpm preferences: %v\n", prefsErr)
	}
	lang := prefs.lang
	if options.lang != "" && len(args) == 2 {
		fmt.Println(lang.text("Language saved.", "语言已保存。"))
		return nil
	}
	if options.command == "help" {
		fmt.Print(helputil.New(p.name, p.version, lang.text(p.description, "从 Pi 中选择模型并启动原生 Codex")).
			WithShortCommand("lc").
			AddUsage("v lc [--config PATH]", "v lc [--config PATH] list|doctor",
				"v lc [--config PATH] provider/model [-- codex args]").
			AddOption("--config PATH", lang.text("Read models.json and the adjacent auth.json", "读取 models.json 和同目录的 auth.json")).
			AddOption("--lang en|zh", lang.text("Set and save the display language", "切换并保存显示语言")).
			AddOption("--thinking LEVEL", lang.text("Choose a Pi thinking level for this launch", "为本次启动指定 Pi 思考深度")).
			AddMode("list", lang.text("List model compatibility without contacting providers", "离线列出模型兼容状态")).
			AddMode("doctor", lang.text("Show config sources, credentials status and native Codex version", "查看配置来源、凭证状态和原生 Codex 版本")).
			WithFooter(lang.text("Ctrl+L switches language. Ctrl+P probes a selected Completions model after confirmation.", "Ctrl+L 切换语言。选中 Completions 模型后按 Ctrl+P 确认探测。")).
			Build())
		return nil
	}
	config, configErr := loadConfiguration(options.config)
	if options.command == "doctor" {
		cli, cliErr := inspectCodex()
		if configErr == nil {
			printConfiguration(config, true, lang)
		}
		if cli.path != "" {
			fmt.Printf("%s %q\n", lang.text("Native Codex", "原生 Codex 路径"), cli.path)
		}
		if cli.version != "" {
			fmt.Printf("%s %s\n", lang.text("Codex version", "Codex 版本"), cli.version)
		}
		return errors.Join(configErr, cliErr)
	}
	if configErr != nil {
		return configErr
	}
	sortModels(config.models)
	if options.command == "list" {
		printConfiguration(config, false, lang)
		return nil
	}
	if options.command == "" && !interactiveTerminal() {
		return errors.New(lang.text("select provider/model explicitly outside a terminal. Run v lc list to see models", "非交互环境须指定 provider/model。运行 v lc list 查看模型"))
	}

	var selected *ResolvedModel
	if options.command != "" {
		provider, model, found := strings.Cut(options.command, "/")
		if !found || !regularString(provider) || !regularString(model) {
			return errors.New(lang.text("expected provider/model. Run v lc list to see models", "请输入 provider/model。运行 v lc list 查看模型"))
		}
		for _, candidate := range config.models {
			if candidate.ID == (modelID{provider, model}) {
				selected = candidate
				break
			}
		}
		if selected == nil {
			return fmt.Errorf(lang.text("model %q is absent from %q", "未找到模型 %q，配置文件为 %q"), options.command, config.path)
		}
		if !selected.launchable() {
			return fmt.Errorf("%s: %s", selected.ID, selected.pickerStatus(lang))
		}
	}
	usable := false
	for _, m := range config.models {
		usable = usable || m.launchable() || m.canProbe()
	}
	if !usable {
		return errors.New(lang.text("no compatible or probeable models. Run v lc list for details", "没有可启动或可探测的模型。运行 v lc list 查看原因"))
	}
	cli, err := inspectCodex()
	if err != nil {
		return err
	}
	for _, note := range config.notes {
		fmt.Fprintln(os.Stderr, note)
	}
	if selected == nil {
		selected, options.thinking, lang, err = chooseModel(config.models, prefs, options.thinking)
		if err != nil || selected == nil {
			return err
		}
	}
	thinking, warning := mappedThinking(selected, options.thinking)
	plan, err := buildLaunch(selected, cli.caps, options.passthrough, thinking)
	if err != nil {
		return err
	}
	if err := saveLastModel(selected.ID); err != nil {
		fmt.Fprintf(os.Stderr, "%s: %v\n", lang.text("Could not save last model", "无法保存上次选择的模型"), err)
	}
	if warning != "" {
		fmt.Fprintf(os.Stderr, "%s: %s\n", selected.ID, lang.diagnostic(warning))
	}
	for _, note := range selected.warnings {
		if options.thinking != "" && note == "Codex controls reasoning and effort" {
			continue
		}
		fmt.Fprintf(os.Stderr, "%s: %s\n", selected.ID, lang.diagnostic(note))
	}
	return replaceProcess(cli.path, plan)
}

func printConfiguration(config *configuration, doctor bool, lang language) {
	sortModels(config.models)
	if doctor {
		fmt.Printf(lang.text("Pi models %q (%s, catalog %s)\nPi credentials %q\n", "Pi 模型配置 %q（%s，目录版本 %s）\nPi 凭证文件 %q\n"), config.path, config.pathSource, piVersion, config.authPath)
	}
	for _, note := range config.notes {
		fmt.Fprintln(os.Stderr, note)
	}
	for _, m := range config.models {
		protocol := m.API.Value
		if protocol == "" {
			protocol = lang.text("unknown", "未知")
		}
		fmt.Printf("%s\t%s\t%s\t%s\n", m.ID, m.Name.Value, protocol, m.pickerStatus(lang))
		if doctor {
			fmt.Printf("  api=%s baseUrl=%s name=%s reasoning=%s input=%s contextWindow=%d (%s) maxTokens=%d (%s)\n",
				m.API.Source, m.BaseURL.Source, m.Name.Source, m.Reasoning.Source, m.Input.Source,
				m.ContextWindow.Value, m.ContextWindow.Source, m.MaxTokens.Value, m.MaxTokens.Source)
			fmt.Printf("  cost=%s headers=%s compat=%s authHeader=%s thinkingLevelMap=%s samplingParams=%s samplingParamsByThinkingLevel=%s promptCache=%s inputLimits=%s credential=%s\n",
				m.Cost.Source, m.Headers.Source, m.Compat.Source, m.AuthHeader.Source, m.ThinkingLevelMap.Source,
				m.SamplingParams.Source, m.SamplingByLevel.Source, m.PromptCache.Source, m.InputLimits.Source, m.auth.label)
			if len(m.warnings) > 0 {
				for _, warning := range m.warnings {
					fmt.Println("  " + lang.diagnostic(warning))
				}
			}
		}
	}
	if len(config.models) == 0 {
		fmt.Println(lang.text("No models declared.", "没有已声明的模型。"))
	}
}
