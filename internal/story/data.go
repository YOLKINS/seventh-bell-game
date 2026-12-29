//go:build !packed

package story

import (
	_ "embed"
	"encoding/json"
)

// The catalogue is editable directly. Go embeds it in the server.
// No player profile or external story directory is needed.
//
//go:embed data.json
var source []byte

func readCatalogue(c *catalogue) error {
	defer func() { source = nil }()
	return json.Unmarshal(source, c)
}
