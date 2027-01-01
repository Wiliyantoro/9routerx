// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package chat

import (
	"bytes"
	stdjson "encoding/json"
	"os"
	"sort"
)

// CacheAlignEnabled reports whether cache-aligned tool ordering (A12) is on.
// Default OFF: unset keeps the request payload byte-identical.
func CacheAlignEnabled() bool {
	return os.Getenv("9ROUTERX_CACHE_ALIGN") == "1"
}

// toolNameShape reads a tool's name from either wire shape: the OpenAI form
// nests it under "function"."name", the Anthropic form puts it top-level.
type toolNameShape struct {
	Name     string `json:"name"`
	Function *struct {
		Name string `json:"name"`
	} `json:"function"`
}

// keyedTool pairs a tool's exact wire bytes with the name it is sorted by.
type keyedTool struct {
	raw  stdjson.RawMessage
	name string
}

// toolsEnvelope isolates just the top-level tools array; json.RawMessage keeps
// every element's exact original bytes (indentation, key order) untouched.
type toolsEnvelope struct {
	Tools []stdjson.RawMessage `json:"tools"`
}

// CacheAlignTools stable-sorts the top-level "tools" array of a request body by
// function name (tie-break: the tool's own raw bytes, so two tools sharing a
// name still land in a deterministic order). Provider prompt caches key on the
// exact request bytes, and a client's tools order is insertion-dependent — so
// two logically identical requests can carry different prefixes and miss the
// cache. Sorting removes that noise without touching any tool's content.
//
// Only the tools array is reordered. Messages, content blocks, system and
// tool_choice are conversation semantics and are left byte-untouched, as is the
// byte formatting of every tool object itself.
//
// The return is (payload, changed). changed=false means the payload is returned
// verbatim — no tools, already sorted, or a shape we will not guess at. A body
// we cannot parse is never an error: alignment is best-effort and must not
// break a request the gateway would otherwise serve.
func CacheAlignTools(body []byte) ([]byte, bool) {
	var env toolsEnvelope
	if err := stdjson.Unmarshal(body, &env); err != nil {
		return body, false
	}
	if len(env.Tools) < 2 {
		return body, false
	}

	keys := make([]keyedTool, len(env.Tools))
	for i, raw := range env.Tools {
		var shape toolNameShape
		_ = stdjson.Unmarshal(raw, &shape)
		name := shape.Name
		if shape.Function != nil {
			name = shape.Function.Name
		}
		keys[i] = keyedTool{raw: raw, name: name}
	}

	// Stable sort on (name, raw bytes): the raw-byte tie-break makes the result
	// independent of insertion order even for duplicate names.
	original := make([]keyedTool, len(keys))
	copy(original, keys)
	sort.SliceStable(keys, func(i, j int) bool {
		if keys[i].name != keys[j].name {
			return keys[i].name < keys[j].name
		}
		return bytes.Compare(keys[i].raw, keys[j].raw) < 0
	})
	sorted := true
	for i := range keys {
		if string(original[i].raw) != string(keys[i].raw) {
			sorted = false
			break
		}
	}
	if sorted {
		return body, false
	}

	// Rebuild just the tools array (compact form; each element's own bytes are
	// untouched) and splice it over the exact top-level value span. Using the
	// recorded byte span avoids re-marshalling guesses that break on
	// HTML-escaped or pretty-printed bodies, and never mistakes a string that
	// happens to contain the tools JSON for the request's own array.
	start, end, ok := topLevelToolsSpan(body)
	if !ok {
		return body, false
	}
	replacement := renderSortedTools(keys)
	out := make([]byte, 0, len(body)-(end-start)+len(replacement))
	out = append(out, body[:start]...)
	out = append(out, replacement...)
	out = append(out, body[end:]...)
	return out, true
}

// topLevelToolsSpan returns the byte span of the top-level "tools" value in
// body. Duplicate keys follow encoding/json's last-wins behavior.
func topLevelToolsSpan(body []byte) (start, end int, ok bool) {
	dec := stdjson.NewDecoder(bytes.NewReader(body))
	tok, err := dec.Token()
	if err != nil {
		return 0, 0, false
	}
	if delim, isDelim := tok.(stdjson.Delim); !isDelim || delim != '{' {
		return 0, 0, false
	}
	for dec.More() {
		keyTok, err := dec.Token()
		if err != nil {
			return 0, 0, false
		}
		key, isKey := keyTok.(string)
		if !isKey {
			return 0, 0, false
		}
		keyEnd := int(dec.InputOffset())
		var raw stdjson.RawMessage
		if err := dec.Decode(&raw); err != nil {
			return 0, 0, false
		}
		if key != "tools" {
			continue
		}
		valueStart := keyEnd
		for valueStart < len(body) && (body[valueStart] == ' ' || body[valueStart] == '	' || body[valueStart] == '\r' || body[valueStart] == '\n') {
			valueStart++
		}
		if valueStart >= len(body) || body[valueStart] != ':' {
			return 0, 0, false
		}
		valueStart++
		for valueStart < len(body) && (body[valueStart] == ' ' || body[valueStart] == '	' || body[valueStart] == '\r' || body[valueStart] == '\n') {
			valueStart++
		}
		start, end, ok = valueStart, int(dec.InputOffset()), true
	}
	return start, end, ok
}

// renderSortedTools renders the sorted tool elements back into a JSON array,
// preserving each element's exact original byte form.
func renderSortedTools(keys []keyedTool) []byte {
	var buf bytes.Buffer
	buf.WriteByte('[')
	for i, k := range keys {
		if i > 0 {
			buf.WriteByte(',')
		}
		buf.Write(k.raw)
	}
	buf.WriteByte(']')
	return buf.Bytes()
}
