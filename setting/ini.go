package setting

import (
	"os"
	"path/filepath"

	"github.com/gookit/ini/v2"
)

var userHomePath string

// Read opens the shared settings without creating files on read-only commands.
func Read() (*ini.Ini, error) {
	path, err := settingsPath()
	if err != nil {
		return nil, err
	}
	settings := ini.New()
	return settings, settings.LoadExists(path)
}

func settingsPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".v_tools", "settings.ini"), nil
}

// Update reads the current settings under a lock and atomically saves one value.
func Update(key, value, section string) error {
	path, err := settingsPath()
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	unlock, err := lockSettings(dir)
	if err != nil {
		return err
	}
	defer unlock()
	settings := ini.New()
	if err := settings.LoadExists(path); err != nil {
		return err
	}
	configKey := key
	if section != "" {
		configKey = section + "." + key
	}
	if existing, ok := settings.GetValue(configKey); ok && existing == value {
		return nil
	}
	if err := settings.Set(key, value, section); err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, "settings-*.ini")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	_, writeErr := settings.WriteTo(file)
	closeErr := file.Close()
	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(file.Name(), path)
}

func InitSetting() {
	var err error
	userHomePath, err = os.UserHomeDir()
	if err != nil {
		panic(err)
	}
	if _, err := os.Stat(userHomePath + "/.v_tools"); os.IsNotExist(err) {
		os.Mkdir(userHomePath+"/.v_tools", 0755)
	}
	if _, err := os.Stat(userHomePath + "/.v_tools/settings.ini"); os.IsNotExist(err) {
		f, err := os.OpenFile(userHomePath+"/.v_tools/settings.ini", os.O_CREATE|os.O_RDONLY, 0600)
		if err != nil {
			panic(err)
		}
		f.Close()
	}
	// loading ini info
	err = ini.LoadExists(userHomePath + "/.v_tools/settings.ini")
	if err != nil {
		panic(err)
	}
}

func SaveSetting() error {
	if userHomePath == "" {
		return nil
	}
	_, err := ini.Default().WriteToFile(userHomePath + "/.v_tools/settings.ini")
	if err != nil {
		return err
	}
	return nil
}

// Set writes a value to the ini config and persists it to disk.
// section is optional; defaults to the empty (default) section.
func Set(key, val, section string) error {
	if err := Update(key, val, section); err != nil {
		return err
	}
	return ini.Set(key, val, section)
}
