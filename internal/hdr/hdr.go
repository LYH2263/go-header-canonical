package hdr

import "net/textproto"

// Get returns the value for the given header key, matching case-insensitively
// per RFC 7230 §3.2. Both the requested key and the map's keys are normalized
// to canonical MIME header form before comparison, so lookups succeed
// regardless of the casing used by either side.
func Get(h map[string]string, key string) string {
	want := textproto.CanonicalMIMEHeaderKey(key)
	for k, v := range h {
		if textproto.CanonicalMIMEHeaderKey(k) == want {
			return v
		}
	}
	return ""
}
