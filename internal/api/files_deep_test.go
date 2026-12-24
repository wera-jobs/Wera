package api

import "testing"

func TestFileNamesKeepAccentedLetters(t *testing.T) {
	for in, want := range map[string]string{
		"Zoë Nuñez-Example": "Zoe_Nunez-Example_Resume.pdf",
		"Søren Łukasz Groß": "Soren_Lukasz_Gross_Resume.pdf",
		"李雷":                "_Resume.pdf",
	} {
		if got := resumeFilename(in, "pdf"); got != want {
			t.Errorf("resumeFilename(%q) = %q, want %q", in, got, want)
		}
	}
}
