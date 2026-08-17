package hdr

import "net/textproto"

func Get(h map[string]string, key string) string {
	ck := textproto.CanonicalMIMEHeaderKey(key)
	if v, ok := h[ck]; ok {
		return v
	}
	for k, v := range h {
		if textproto.CanonicalMIMEHeaderKey(k) == ck {
			return v
		}
	}
	return ""
}
