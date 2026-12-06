package cli

import "encoding/json"

// jsonPretty restores indented JSON on demand; the default is compact, because
// agents pay for every character they parse.
var jsonPretty bool

func encodeJSON(value any) ([]byte, error) {
	if jsonPretty {
		return json.MarshalIndent(value, "", "  ")
	}
	return json.Marshal(value)
}
