package plugin_lcwpm

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"encoding/json"
)

// Pi 1.8.0, @earendil-works/pi-ai dist/models.generated.js and
// dist/env-api-keys.js. The snapshot contains static chat metadata and
// official environment variable names, with no user configuration.
const piVersion = "1.8.0"

//go:embed pi-1.8.0-models.json.gz
var piCatalog []byte

type catalogProvider struct {
	Models  []RawModel `json:"models"`
	EnvKeys []string   `json:"envKeys"`
}

func readCatalog() (map[string]json.RawMessage, error) {
	reader, err := gzip.NewReader(bytes.NewReader(piCatalog))
	if err != nil {
		return nil, err
	}
	defer reader.Close()
	var catalog map[string]json.RawMessage
	err = json.NewDecoder(reader).Decode(&catalog)
	return catalog, err
}
