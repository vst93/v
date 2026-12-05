//go:build (!linux && !darwin) || android || ios

package plugin_lcwpm

import "errors"

func launchSupported() error {
	return errors.New("native process replacement is supported on macOS and Linux")
}

func replaceProcess(string, launchPlan) error { return launchSupported() }
