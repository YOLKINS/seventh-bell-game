//go:build packed

package story

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"encoding/json"
)

// scripts/build.sh compresses the same JSON in a temporary source tree.
//
//go:embed data.json.gz
var source []byte

func readCatalogue(c *catalogue) error {
	defer func() { source = nil }()
	r, err := gzip.NewReader(bytes.NewReader(source))
	if err != nil {
		return err
	}
	defer r.Close()
	return json.NewDecoder(r).Decode(c)
}
