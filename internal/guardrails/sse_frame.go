// 9RouterX — derived from the work of https://github.com/yanstd888/ — port and modifications by the maintainers — https://t.me/aiclub_id
package guardrails

import (
	"bytes"
	json "encoding/json/v2"
	"strings"
)

// The outbound tap judges the text a model produced, not the bytes the wire
// carried. Those are not the same thing: an address split across two deltas is
// `"billing@acme-"` and `"corp.com"` in JSON but `billing@acme-corp.com` in
// text, and only the second form matches anything. So each event is decoded,
// its model-visible text is extracted, and the event is re-encoded from the
// masked result.
//
// Every other line of an event — its name, its id, any comment — is carried over
// untouched, so filtering never rewrites framing the client depends on.

// sseEventSeparator ends an event, per the SSE spec.
const sseEventSeparator = "\n\n"

// nextSSEEvent splits the first complete event off an accumulated byte buffer.
// It reports false when the buffer holds no complete event yet, leaving the
// caller holding the partial one until the rest of it arrives.
func nextSSEEvent(buf []byte) (event, rest []byte, ok bool) {
	normalized := bytes.ReplaceAll(buf, []byte("\r\n"), []byte("\n"))
	idx := bytes.Index(normalized, []byte(sseEventSeparator))
	if idx < 0 {
		return nil, buf, false
	}
	end := idx + len(sseEventSeparator)
	return normalized[:end], normalized[end:], true
}

// sseDataFields returns an event's data fields and whether it carried any. An
// event with only comments or an event name carries nothing a policy can judge
// and is relayed untouched.
func sseDataFields(event []byte) (fields [][]byte, ok bool) {
	for _, line := range bytes.Split(bytes.TrimRight(event, "\n"), []byte("\n")) {
		if bytes.HasPrefix(line, []byte(":")) {
			continue // comment / keep-alive
		}
		field, value, found := bytes.Cut(line, []byte(":"))
		if !found || string(field) != "data" {
			continue
		}
		// Per the SSE spec, strip a single optional leading space.
		fields = append(fields, bytes.TrimPrefix(value, []byte(" ")))
	}
	return fields, len(fields) > 0
}

// ssePayload is the joined data fields of an event, which is what a scanner
// judges.
func ssePayload(event []byte) ([]byte, bool) {
	fields, ok := sseDataFields(event)
	if !ok {
		return nil, false
	}
	return bytes.Join(fields, []byte("\n")), true
}

// splitEvent separates an event's non-data lines from its data fields, so the
// envelope can be rebuilt around a masked payload.
func splitEvent(event []byte) (prefix []byte, fields [][]byte) {
	for _, line := range bytes.Split(bytes.TrimRight(event, "\n"), []byte("\n")) {
		if bytes.HasPrefix(line, []byte(":")) {
			prefix = append(prefix, line...)
			prefix = append(prefix, '\n')
			continue
		}
		field, _, found := bytes.Cut(line, []byte(":"))
		if found && string(field) == "data" {
			fields = append(fields, bytes.TrimPrefix(bytes.TrimPrefix(line, []byte("data:")), []byte(" ")))
			continue
		}
		prefix = append(prefix, line...)
		prefix = append(prefix, '\n')
	}
	return prefix, fields
}

// rebuildEvent writes a masked payload back into an event's envelope.
func rebuildEvent(prefix []byte, payload []byte) []byte {
	out := bytes.NewBuffer(make([]byte, 0, len(prefix)+len(payload)+16))
	out.Write(prefix)
	out.WriteString("data: ")
	out.Write(payload)
	out.WriteString("\n\n")
	return out.Bytes()
}

// decodePayload decodes one event's JSON payload, reporting whether it is JSON
// at all.
//
// It is not for a sentinel ("[DONE]"), a bare usage chunk, or a provider's own
// error frame — none of which carry model text a policy would judge, and all of
// which are relayed exactly as they arrived.
func decodePayload(payload []byte) (map[string]any, bool) {
	var decoded map[string]any
	if err := json.Unmarshal(payload, &decoded); err != nil {
		return nil, false
	}
	return decoded, true
}

var anthropicDeltaKeys = [...]string{"text", "thinking", "partial_json"}

// payloadText returns, in document order, the strings a policy judges: the
// delta content on an OpenAI or Responses chunk, or the text delta on an
// Anthropic one.
//
// Only those are judged. A whole-payload scan would also read the fields a
// provider put there — ids, model names, finish reasons — and a detector that
// fired on those would redact metadata the client needs to make sense of the
// frame.
func payloadText(payload map[string]any) []string {
	var out []string
	for _, choice := range sliceOf(payload["choices"]) {
		choiceMap, ok := choice.(map[string]any)
		if !ok {
			continue
		}
		delta, ok := choiceMap["delta"].(map[string]any)
		if !ok {
			continue
		}
		if text, ok := delta["content"].(string); ok {
			out = append(out, text)
		}
		if text, ok := delta["refusal"].(string); ok {
			out = append(out, text)
		}
		for _, call := range sliceOf(delta["tool_calls"]) {
			callMap, ok := call.(map[string]any)
			if !ok {
				continue
			}
			fn, ok := callMap["function"].(map[string]any)
			if !ok {
				continue
			}
			if text, ok := fn["arguments"].(string); ok {
				out = append(out, text)
			}
		}
	}
	if block, ok := payload["content_block"].(map[string]any); ok {
		if text, ok := block["text"].(string); ok {
			out = append(out, text)
		}
	}
	switch d := payload["delta"].(type) {
	case string:
		out = append(out, d)
	case map[string]any:
		for _, k := range anthropicDeltaKeys {
			if text, ok := d[k].(string); ok {
				out = append(out, text)
			}
		}
	}
	return out
}

// sliceOf normalises a decoded JSON array.
func sliceOf(v any) []any {
	s, _ := v.([]any)
	return s
}

// setPayloadText writes replacement strings back into a decoded payload, in the
// same order payloadText returned them.
func setPayloadText(payload map[string]any, values []string) {
	i := 0
	next := func() string {
		if i >= len(values) {
			// A caller that supplied fewer values than the payload has judged
			// slots must not panic mid-stream. Empty is the safe fallback: the
			// slot's original text may be exactly what a policy redacted.
			return ""
		}
		v := values[i]
		i++
		return v
	}
	for _, choice := range sliceOf(payload["choices"]) {
		choiceMap, ok := choice.(map[string]any)
		if !ok {
			continue
		}
		delta, ok := choiceMap["delta"].(map[string]any)
		if !ok {
			continue
		}
		if _, ok := delta["content"].(string); ok {
			delta["content"] = next()
		}
		if _, ok := delta["refusal"].(string); ok {
			delta["refusal"] = next()
		}
		for _, call := range sliceOf(delta["tool_calls"]) {
			callMap, ok := call.(map[string]any)
			if !ok {
				continue
			}
			fn, ok := callMap["function"].(map[string]any)
			if !ok {
				continue
			}
			if _, ok := fn["arguments"].(string); ok {
				fn["arguments"] = next()
			}
		}
	}
	if block, ok := payload["content_block"].(map[string]any); ok {
		if _, ok := block["text"].(string); ok {
			block["text"] = next()
		}
	}
	switch d := payload["delta"].(type) {
	case string:
		payload["delta"] = next()
	case map[string]any:
		for _, k := range anthropicDeltaKeys {
			if _, ok := d[k].(string); ok {
				d[k] = next()
			}
		}
	}
}

// joinText concatenates a frame's judged strings.
//
// The join is deliberately empty: it makes every string's offset in the joined
// text the same in the original and in the masked text, which is what lets a
// replacement be written back into the exact event that carried it.
func joinText(parts []string) string { return strings.Join(parts, "") }

// decodeOrNil decodes a payload, reporting false for anything that is not a
// JSON object.
func decodeOrNil(payload []byte) (map[string]any, bool) {
	decoded, ok := decodePayload(payload)
	return decoded, ok
}

// edit is one replacement in the diff between an original string and its
// masked form: original[start:end] became text, and everything outside the
// edits is unchanged.
type edit struct {
	start, end int
	text       string
}

// remap distributes a masked window back across the frames that produced it.
//
// Each frame contributed a known span of the original text, and only the frames
// the redaction actually touched may change. A redaction is a list of separate
// replacements, not one region: two matches in one window leave unchanged text
// between them that belongs to its own frame or slot. So the individual edits
// are recovered first, and each is given whole to the slot it starts in.
// Splitting a replacement by the original span lengths would chop it in half
// across two frames ("[REDACT" then "ED]"), which is exactly the artefact the
// redaction was supposed to prevent.
func remap(original, masked string, spans []int) []string {
	return distribute(original, spans, editsBetween(original, masked))
}

// editsBetween recovers the individual replacements between original and
// masked.
//
// masked is original with each matched span swapped for its redaction, so the
// two agree outside those spans. Walking that agreement and resyncing on the
// longest common run keeps every redaction a separate edit: a single
// prefix/replacement/suffix triple would swallow the unchanged text between two
// matches into one replacement and hand it to the first slot.
func editsBetween(original, masked string) []edit {
	var edits []edit
	i, j := 0, 0
	for {
		for i < len(original) && j < len(masked) && original[i] == masked[j] {
			i++
			j++
		}
		if i == len(original) && j == len(masked) {
			return edits
		}
		ai, bj, run := longestCommon(original[i:], masked[j:])
		if run == 0 {
			// Nothing agrees any more, so the remainder is one replacement.
			return append(edits, edit{start: i, end: len(original), text: masked[j:]})
		}
		edits = append(edits, edit{start: i, end: i + ai, text: masked[j : j+bj]})
		i += ai + run
		j += bj + run
	}
}

// longestCommon finds the longest run of bytes shared by a and b, preferring
// its earliest occurrence in a. It returns where the run starts in each string
// and its length.
func longestCommon(a, b string) (ai, bj, length int) {
	states := suffixAutomaton(b)
	match, run := 0, 0
	for p := 0; p < len(a); p++ {
		c := a[p]
		for match != 0 {
			if _, ok := states[match].next[c]; ok {
				break
			}
			match = states[match].link
			run = states[match].length
		}
		if next, ok := states[match].next[c]; ok {
			match = next
			run++
		} else {
			match, run = 0, 0
		}
		if run > length {
			length = run
			ai = p - run + 1
			bj = states[match].end - run + 1
		}
	}
	return ai, bj, length
}

// samState is one state of a suffix automaton.
type samState struct {
	next   map[byte]int
	link   int
	length int
	// end is a position in the source where the state's longest string ends.
	end int
}

// suffixAutomaton builds the suffix automaton of s.
//
// It is here so the longest common run of two strings is found in linear time:
// a quadratic comparison would be simpler, but remap runs on every released
// window and a frame's text is not bounded by anything small.
func suffixAutomaton(s string) []samState {
	states := []samState{{next: map[byte]int{}, link: -1}}
	last := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		cur := len(states)
		states = append(states, samState{next: map[byte]int{}, length: states[last].length + 1, end: i})
		p := last
		for p != -1 {
			if _, ok := states[p].next[c]; ok {
				break
			}
			states[p].next[c] = cur
			p = states[p].link
		}
		if p == -1 {
			states[cur].link = 0
		} else if q := states[p].next[c]; states[p].length+1 == states[q].length {
			states[cur].link = q
		} else {
			clone := len(states)
			next := make(map[byte]int, len(states[q].next))
			for k, v := range states[q].next {
				next[k] = v
			}
			states = append(states, samState{next: next, link: states[q].link, length: states[p].length + 1, end: states[q].end})
			for ; p != -1 && states[p].next[c] == q; p = states[p].link {
				states[p].next[c] = clone
			}
			states[q].link = clone
			states[cur].link = clone
		}
		last = cur
	}
	return states
}

// distribute writes masked back into the slots that produced original.
//
// A slot owns its half-open span of original, so an edit that starts exactly on
// a boundary belongs to the slot it starts in, not to the one before it. An
// edit spanning slots stays whole where it starts, and the characters it covers
// in later slots are dropped rather than duplicated. A pure insertion at the
// very end has no slot after it to own it, so the last slot takes it.
func distribute(original string, spans []int, edits []edit) []string {
	out := make([]string, len(spans))
	pos, e := 0, 0
	for i, size := range spans {
		// Clamp: a frame whose text is empty must not advance the cursor past
		// the text, or the slice below runs off the end of the string.
		end := min(pos+max(size, 0), len(original))
		if end < pos {
			end = pos
		}
		var b strings.Builder
		for p := pos; p < end; {
			if e >= len(edits) || edits[e].start >= end {
				b.WriteString(original[p:end])
				break
			}
			ed := edits[e]
			if ed.start > p {
				b.WriteString(original[p:ed.start])
				p = ed.start
			}
			// The text is written once, by the slot the edit starts in;
			// later slots only lose the characters it covers.
			if p == ed.start {
				b.WriteString(ed.text)
			}
			p = min(ed.end, end)
			if ed.end <= end {
				e++
			}
		}
		if i == len(spans)-1 {
			for ; e < len(edits) && edits[e].start == len(original); e++ {
				b.WriteString(edits[e].text)
			}
		}
		out[i] = b.String()
		pos = end
	}
	return out
}
