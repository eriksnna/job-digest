package jobs

import "testing"

func TestFilterKeep(t *testing.T) {
	f := Filter{
		Include:   []string{"backend", "python"},
		Exclude:   []string{"senior"},
		Locations: []string{"worldwide", "latam"},
	}

	tests := []struct {
		name string
		job  Job
		want bool
	}{
		{"match", Job{Title: "Backend Developer", Location: "Worldwide"}, true},
		{"excluded word", Job{Title: "Senior Backend Developer", Location: "Worldwide"}, false},
		{"wrong location", Job{Title: "Python Developer", Location: "USA"}, false},
		{"no include word", Job{Title: "Sales Manager", Location: "LATAM"}, false},
	}

	for _, tt := range tests {
		if got := f.Keep(tt.job); got != tt.want {
			t.Errorf("%s: Keep(%q, %q) = %v, want %v", tt.name, tt.job.Title, tt.job.Location, got, tt.want)
		}
	}
}
