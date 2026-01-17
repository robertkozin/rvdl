package core2

import "testing"

func TestMatchRedditURL(t *testing.T) {
	var tests = []struct {
		url string
		typ string
		id  string
	}{
		{"https://v.redd.it/abc123", "video", "abc123"},
	}

	for _, test := range tests {
		t.Run(test.url, func(t *testing.T) {
			typ, id := match(test.url)
			if typ != test.typ {
				t.Errorf("match %v: got type %v, want %v", test.url, typ, test.typ)
			}
			if id != test.id {
				t.Errorf("match %v: got id %v, want %v", test.url, id, test.id)
			}
		})
	}
}
