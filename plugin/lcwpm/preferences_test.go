package plugin_lcwpm

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPreferencesRoundTrip(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	dir := filepath.Join(home, ".v_tools")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "settings.ini")
	writeFixture(t, path, "[gcm]\nlang = en\n")
	id := modelID{"provider", `family/模型 %2F + "${EXAMPLE}"`}

	if err := saveLanguage(chinese); err != nil {
		t.Fatal(err)
	}
	if err := saveLastModel(id); err != nil {
		t.Fatal(err)
	}
	prefs, err := loadPreferences()
	if err != nil || prefs.lang != chinese || prefs.lastModel != id.String() {
		t.Fatalf("saved preferences = %+v, err = %v", prefs, err)
	}
	if err := saveLanguage(english); err != nil {
		t.Fatal(err)
	}
	prefs, err = loadPreferences()
	if err != nil || prefs.lang != english || prefs.lastModel != id.String() {
		t.Fatalf("updated preferences = %+v, err = %v", prefs, err)
	}
	data, err := os.ReadFile(path)
	if err != nil || !strings.Contains(string(data), "[gcm]\nlang = en") {
		t.Errorf("existing settings were lost: %v", err)
	}
}
