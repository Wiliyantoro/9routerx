// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package executor

import (
	"bytes"
	"encoding/json"
	"os"
)

// continuationsSignals are the upstream error markers that mean the prior-turn
// reasoning carried a corrupted/undecryptable signature. They mirror the three
// signals the Responses continuation recovery recognises
// (gpt-load codexrecovery.classify): a thinking signature the upstream refuses,
// an encrypted_content blob that fails validation, and one whose decryption
// failed. Matching on these means the recovery only retries an error it can
// actually fix by cleaning the history.
var continuationsSignals = []string{
	"thinking signature is invalid",
	"invalid_encrypted_content",
	"encrypted content decryption failed",
	"invalid encrypted content",
}

// classifyResponsesContinuationError reports whether an upstream error body is
// one of the corruption signals the Responses continuation recovery can fix. A
// body that does not match any signal returns false, so unrelated upstream
// errors keep their existing single-attempt path rather than being retried.
func classifyResponsesContinuationError(body []byte) bool {
	for _, sig := range continuationsSignals {
		if bytes.Contains(body, []byte(sig)) {
			return true
		}
	}
	return false
}

// stripCorruptedReasoning removes the prior-turn reasoning items and any
// encrypted_content fields from a Responses request body, returning the cleaned
// body and whether anything changed. It preserves the order of the surviving
// items (messages, tool calls). A clean body reports changed=false so the caller
// does not retry identical bytes.
func stripCorruptedReasoning(body []byte) ([]byte, bool) {
	var m map[string]any
	if err := json.Unmarshal(body, &m); err != nil {
		return body, false
	}
	inList, ok := m["input"].([]any)
	if !ok {
		return body, false
	}
	clean := make([]any, 0, len(inList))
	changed := false
	for _, item := range inList {
		itemMap, isMap := item.(map[string]any)
		if !isMap {
			clean = append(clean, item)
			continue
		}
		if t, _ := itemMap["type"].(string); t == "reasoning" {
			changed = true
			continue
		}
		if _, hasEnc := itemMap["encrypted_content"]; hasEnc {
			delete(itemMap, "encrypted_content")
			changed = true
		}
		if _, hasEnc := itemMap["reasoning_encrypted_content"]; hasEnc {
			delete(itemMap, "reasoning_encrypted_content")
			changed = true
		}
		clean = append(clean, itemMap)
	}
	if !changed {
		return body, false
	}
	m["input"] = clean
	out, err := marshalStable(m)
	if err != nil {
		return body, false
	}
	return out, true
}

// responsesRecoveryEnabled reports whether the Codex /v1/responses continuation
// recovery is switched on. Set 9ROUTERX_RESPONSES_RECOVERY=1 to enable. Default
// OFF: an unset variable keeps the existing single-attempt behavior byte-identical.
func responsesRecoveryEnabled() bool {
	return os.Getenv("9ROUTERX_RESPONSES_RECOVERY") == "1"
}
