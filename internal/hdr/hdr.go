package hdr

func Get(h map[string]string, key string) string {
	// BUG: case sensitive
	return h[key]
}
