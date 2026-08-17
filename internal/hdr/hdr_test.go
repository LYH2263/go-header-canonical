package hdr

import "testing"

func TestLookupContentType(t *testing.T) {
	h := map[string]string{"Content-Type": "text/plain"}
	if Get(h, "content-type") != "text/plain" {
		t.Fatal("expected canonical lookup")
	}
}

func TestGetIsCaseInsensitive(t *testing.T) {
	cases := []struct {
		name string
		h    map[string]string
		key  string
		want string
	}{
		{
			name: "canonical map key, lowercase lookup",
			h:    map[string]string{"Content-Type": "text/plain"},
			key:  "content-type",
			want: "text/plain",
		},
		{
			name: "lowercase map key, canonical lookup",
			h:    map[string]string{"content-type": "text/plain"},
			key:  "Content-Type",
			want: "text/plain",
		},
		{
			name: "uppercase map key, mixed lookup",
			h:    map[string]string{"CONTENT-TYPE": "application/json"},
			key:  "CoNtEnT-TyPe",
			want: "application/json",
		},
		{
			name: "multi-word header normalized",
			h:    map[string]string{"X-Forwarded-For": "1.2.3.4"},
			key:  "x-forwarded-for",
			want: "1.2.3.4",
		},
		{
			name: "missing key returns empty",
			h:    map[string]string{"Content-Type": "text/plain"},
			key:  "accept",
			want: "",
		},
		{
			name: "empty map returns empty",
			h:    map[string]string{},
			key:  "content-type",
			want: "",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Get(tc.h, tc.key); got != tc.want {
				t.Fatalf("Get(%v, %q) = %q, want %q", tc.h, tc.key, got, tc.want)
			}
		})
	}
}
