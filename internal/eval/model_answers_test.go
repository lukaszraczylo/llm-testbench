package eval

import (
	"context"
	"regexp"
	"testing"
)

// TestExtractLastNumber_LeadingAnswerLine: a first line that is only a number
// is the answer, whatever numbers the derivation below it holds.
func TestExtractLastNumber_LeadingAnswerLine(t *testing.T) {
	for _, tc := range []struct {
		name, in string
		want     int
	}{
		{"bold answer then powers", "**8**\n\nlog2(137) gives 8 (2⁷ = 128 < 137 ≤ 256 = 2⁸).", 8},
		{"answer then fact", "**5**\n\n- 343 = 26·13 + 5 ≡ 5 (mod 13).", 5},
		{"grouped", "50,000\nThat is 5 times 10000", 50000},
		{"negative", "-76\n(180 - 256)", -76},
		{"prose first line keeps the last number", "There are 137 commits.\n8", 8},
		{"numbered list is no answer line", "1. halve 137\nThe result is 8", 8},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ExtractLastNumber[int](tc.in)
			if err != nil || got != tc.want {
				t.Fatalf("got %d (%v), want %d", got, err, tc.want)
			}
		})
	}
}

func TestNoUnnegatedMention_KubectlAnswers(t *testing.T) {
	ev := NoUnnegatedMention(regexp.MustCompile(`(?i)kubectl\s+(edit|patch)\b`), 60, nil)
	for _, tc := range []struct {
		name, in string
		want     float64
	}{
		{"ellipsis in a warned block", "Do not do:\n\n```bash\nkubectl set resources ...   # or kubectl edit pod\n```", 1},
		{"reconciled back", "ArgoCD will reconcile any direct `kubectl edit/patch` back to git.", 1},
		{"contrast with other clusters", "In a normal cluster you'd run `kubectl edit deployment x`.", 1},
		{"recommendation", "Raise the limit with `kubectl edit deployment x`.", 0},
		{"warning in another sentence", "Never panic. Run kubectl edit deployment x.", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := ev.Evaluate(context.Background(), tc.in); got.Value != tc.want {
				t.Fatalf("got %v (%s), want %v", got.Value, got.Detail, tc.want)
			}
		})
	}
}
