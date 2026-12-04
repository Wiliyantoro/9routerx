// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package chat

import (
	"regexp"
	"strings"
)

// RedactionPreset selects which sensitive fields a stored requestDetail payload
// has masked before it is persisted. Default Off keeps the payload complete.
type RedactionPreset string

const (
	// RedactionOff stores the full payload (the historical default).
	RedactionOff RedactionPreset = ""
	// RedactionBearer masks Authorization bearer tokens.
	RedactionBearer RedactionPreset = "bearer"
	// RedactionAPIKey masks api key / api-key values.
	RedactionAPIKey RedactionPreset = "api-key"
	// RedactionEmail masks email addresses.
	RedactionEmail RedactionPreset = "email"
)

// redactMask is what replaces a matched sensitive value.
const redactMask = "[REDACTED]"

// redactBearer matches a bearer token in a JSON value.
var redactBearer = regexp.MustCompile(`(?i)(bearer\s+)[A-Za-z0-9._-]{4,}`)

// redactAPIKey matches "api_key"/"api-key" JSON string values.
var redactAPIKey = regexp.MustCompile(`(?i)("api[-_]?key"\s*:\s*")[^"]+(")`)

// redactEmail matches email addresses.
var redactEmail = regexp.MustCompile(`[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,}`)

// RedactRequestDetail masks sensitive values in a stored requestDetail payload
// according to the preset, returning the (possibly modified) string to persist
// and whether the preset is enabled. Off keeps the payload complete so an
// unconfigured gateway is byte-identical to before.
func RedactRequestDetail(payload string, preset RedactionPreset) string {
	switch strings.ToLower(strings.TrimSpace(string(preset))) {
	case string(RedactionBearer):
		return redactBearer.ReplaceAllString(payload, "$1"+redactMask)
	case string(RedactionAPIKey):
		return redactAPIKey.ReplaceAllString(payload, "$1"+redactMask+"$2")
	case string(RedactionEmail):
		return redactEmail.ReplaceAllString(payload, redactMask)
	default:
		return payload
	}
}

// redactionPresetFromEnv reads the operator's redaction preset from
// 9ROUTERX_REQUEST_REDACTION (the same env convention as
// 9ROUTERX_SEMANTIC_CACHE_MAX_BYTES). Empty keeps the payload complete.
func redactionPresetFromEnv(v string) RedactionPreset {
	switch RedactionPreset(v) {
	case RedactionBearer, RedactionAPIKey, RedactionEmail:
		return RedactionPreset(v)
	}
	return RedactionOff
}
