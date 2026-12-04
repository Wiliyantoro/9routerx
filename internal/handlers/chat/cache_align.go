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
	// untouched) and splice it over the original. Splicing only when the value
	// bytes are unique in the body means a nested "tools" copy can never be
	// mistaken for the request's own — a repeated sequence makes us decline to
	// guess rather than corrupt an inner array.
	search, err := stdjson.Marshal(env.Tools)
	if err != nil {
		return body, false
	}
	if bytes.Count(body, search) != 1 {
		return body, false
	}
	replacement := renderSortedTools(keys)
	idx := bytes.Index(body, search)
	out := make([]byte, 0, len(body)-len(search)+len(replacement))
	out = append(out, body[:idx]...)
	out = append(out, replacement...)
	out = append(out, body[idx+len(search):]...)
	return out, true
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
