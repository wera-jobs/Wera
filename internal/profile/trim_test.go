package profile

import "testing"

// A draft over its limit ends at a sentence and keeps its paragraphs (#472).
func TestTrimWords(t *testing.T) {
	for _, c := range []struct {
		in   string
		n    int
		want string
	}{
		{"One two three.", 5, "One two three."},
		{"One two three four five six.", 5, "One two three four five six."}, // a fifth over is fine
		{"I ran the lab.\n\nThen I led it. After that I moved on to other things entirely.", 10, "I ran the lab.\n\nThen I led it."},
		{"one two three four five six seven eight nine ten", 5, "one two three four five"},
		{"Yes. I have worked with many large teams across several countries for years", 10, "Yes. I have worked with many large teams across several"},
	} {
		if got := trimWords(c.in, c.n); got != c.want {
			t.Errorf("trimWords(%q, %d) = %q, want %q", c.in, c.n, got, c.want)
		}
	}
}
