package jobs

import "testing"

func TestContainsWord(t *testing.T) {
	tests := []struct {
		text string
		word string
		want bool
	}{
		{"Junior Java Developer", "java", true},
		{"JavaScript Developer", "java", false},
		{"Backend Engineer", "backend", true},
		{"Back-End Engineer", "back-end", true},
		{"Capital Markets Analyst", "api", false},
		{"REST API Developer", "api", true},
		{"C# Developer", "c#", true},
		{"Full Stack Developer", "full stack", true},
		{"Google Cloud Engineer", "go", false},
	}

	for _, tt := range tests {
		got := containsWord(tt.text, tt.word)
		if got != tt.want {
			t.Errorf("containsWord(%q, %q) = %v, want %v", tt.text, tt.word, got, tt.want)
		}
	}
}
