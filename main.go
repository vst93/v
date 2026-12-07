package main

import (
	"fmt"
	"io"
	"os"
	"v/service"
	"v/setting"
	updater "v/update"
)

func main() {
	var err error

	args := os.Args[1:]
	if len(args) == 0 {
		args = []string{"-h"}
	}
	firstArg := args[0]
	if firstArg == "update" {
		if err := updater.Run(args[1:], service.VVersion); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}

	// Command aliases come from each plugin's GetAliases().
	plugins := service.Plugin{}
	pluginList := plugins.List()
	aliases := map[string]string{}
	for _, p := range pluginList {
		for _, alias := range p.GetAliases() {
			aliases[alias] = p.GetCommand()
		}
	}
	if real, ok := aliases[firstArg]; ok {
		firstArg = real
	}

	// lcwpm reads shared preferences itself and hands stdin directly to Codex.
	if firstArg != "lcwpm" {
		setting.InitSetting()
		if stat, err := os.Stdin.Stat(); err == nil && stat.Mode()&os.ModeNamedPipe != 0 {
			bytes, _ := io.ReadAll(os.Stdin)
			args = append(args, "-pipe", string(bytes))
		}
	}

	switch firstArg {
	case "-help", "--help", "-h":
		fmt.Println(service.Help())
		return
	case "-v", "-version", "--version":
		fmt.Println(service.VVersion)
		return
	}

	for _, plugin := range pluginList {
		if plugin.GetCommand() == firstArg {
			err = plugin.Run(args[1:])
			if err != nil {
				if firstArg == "lcwpm" {
					fmt.Fprintln(os.Stderr, err)
					os.Exit(1)
				}
				fmt.Println(err)
				return
			}
			defer plugin.Stop()
			return
		}
	}

	fmt.Printf("Unknown command: %s\nRun `v -h` to see the available commands.\n", firstArg)
}
