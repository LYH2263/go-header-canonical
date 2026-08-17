package hdr

import "testing"

func TestLookupContentType(t *testing.T) {
	h := map[string]string{"Content-Type": "text/plain"}
	if Get(h, "content-type") != "text/plain" {
		t.Fatal("expected canonical lookup")
	}
}
