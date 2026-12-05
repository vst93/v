//go:build !linux && !darwin

package setting

func lockSettings(string) (func(), error) {
	return func() {}, nil
}
