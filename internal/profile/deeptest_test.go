package profile

import (
	"strings"
	"testing"
	"time"
)

// Found on live applications on Dec 24.

func TestDatesKeepTheirComma(t *testing.T) {
	for in, want := range map[string]string{
		"I can start January 15, 2027.":            "I can start January 15, 2027.",
		"In 2019, 20 planners used it.":            "In 2019, 20 planners used it.",
		"From 2019 – 2021 I led it — the rollout.": "From 2019-2021 I led it, the rollout.",
		"Saved 10—15 hours":                        "Saved 10-15 hours",
	} {
		if got := CleanLetter(in); got != want {
			t.Errorf("CleanLetter(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestNeedsInputTalksToTheReader(t *testing.T) {
	_, needs := SplitNeedsInput("NEEDS_INPUT: The candidate has no portfolio on file. Add the candidate's best link, or say what the candidate built.")
	if want := "You have no portfolio on file. Add your best link, or say what you built."; needs != want {
		t.Errorf("needs = %q, want %q", needs, want)
	}
}

func TestOnlyTheyKnow(t *testing.T) {
	for _, q := range []string{
		"Do you have any non-solicit, non-compete or federal post-employment restrictions?",
		"Are you bound by any agreement that would limit your work here?",
		"Have you ever been convicted of a felony?",
		"Have you been terminated from a position?",
		"Are you related to anyone who works at Acme?",
	} {
		if !OnlyTheyKnow(q) {
			t.Errorf("the AI would answer %q", q)
		}
	}
	for _, q := range []string{
		"Why do you want to work at Acme?",
		"Describe how you handle conflicts of interest between teams.",
		"Do you have experience negotiating non-compete agreements?",
		"Are you legally authorized to work in the United States?",
	} {
		if OnlyTheyKnow(q) {
			t.Errorf("the AI would not answer %q", q)
		}
	}
}

func TestAutofillLeavesWhatItCannotKnow(t *testing.T) {
	fields := []FormField{
		{ID: "a", Label: "Do you have a non-compete agreement?", Kind: "radio", Options: []string{"Yes", "No"}},
		{ID: "b", Label: "Hours per week in your current role", Kind: "text"},
		{ID: "c", Label: "Is this applicable?", Kind: "select", Options: []string{"Applicable", "Not applicable"}},
	}
	got, err := ParseAutofill(`{"answers":[{"id":"a","value":"No","confidence":"low"},{"id":"b","value":"Not stated","confidence":"low"},{"id":"c","value":"Not applicable","confidence":"low"}]}`, fields, time.Now())
	if err != nil || len(got) != 1 || got[0].ID != "c" {
		t.Errorf("autofill = %+v, %v", got, err)
	}
}

func TestAnswerRulesKeepFactsWhereTheyBelong(t *testing.T) {
	sys := AnswerMessages(AnswerInput{Question: "Have you used AI tools?"})[0].Content
	for _, want := range []string{"only to the job, project or school", "never talk around it", `never as "the candidate"`} {
		if !strings.Contains(sys, want) {
			t.Errorf("the instructions lost %q", want)
		}
	}
}
