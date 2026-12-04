// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package tokensaver

import "os"

// ShrinkEnabled reports whether B3 tool-catalog compression is switched on.
// Default OFF: unset keeps the request body byte-identical to what arrived.
func ShrinkEnabled() bool {
	return os.Getenv("9ROUTERX_TOOL_CATALOG_SHRINK") == "1"
}

// shrinkableStringKeys are the PROSE keys stripped when the catalog is shrunk.
// They carry examples and guidance the model can do without, so dropping them
// costs tokens but not correctness.
var shrinkableStringKeys = []string{
	"description",
	"examples",
	"example",
	"x-examples",
	"title",
}

// ShrinkToolCatalog compresses the `tools` array of a chat request body when
// enabled: it strips long descriptions, examples and schema prose while keeping
// every tool present and every constraint the model needs to emit a VALID tool
// call intact — name, type, enum, default, required, const, $ref.
//
// When enabled is false the body is returned unchanged (byte-identical): the
// historical path. A body with no `tools` array, or an empty one, is returned
// as-is either way.
//
// The shrink walks each tool object recursively and edits it IN PLACE, so the
// caller's map is mutated; the returned value is the same map for chaining.
func ShrinkToolCatalog(body map[string]any, enabled bool) map[string]any {
	if !enabled || body == nil {
		return body
	}
	raw, ok := body["tools"]
	if !ok {
		return body
	}
	tools, ok := raw.([]any)
	if !ok || len(tools) == 0 {
		return body
	}
	for _, tool := range tools {
		shrinkNode(tool)
	}
	return body
}

// shrinkNode strips prose keys from one node and recurses into every value that
// could carry more schema. Constraint keys (enum, default, required, const,
// $ref, type, properties, ...) are never in the prose lists, so they survive.
func shrinkNode(node any) {
	switch typed := node.(type) {
	case map[string]any:
		for _, key := range shrinkableStringKeys {
			delete(typed, key)
		}
		for _, v := range typed {
			shrinkNode(v)
		}
	case []any:
		for _, v := range typed {
			shrinkNode(v)
		}
	}
}
