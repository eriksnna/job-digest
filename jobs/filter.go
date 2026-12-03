package jobs

// Filter decides which jobs to keep
type Filter struct {
	Include   []string // title must have at least one of these
	Exclude   []string // title must have none of these
	Locations []string // location must have at least one of these
}

// keep reports whether job passes the filter
func (f Filter) Keep(job Job) bool {
	return containsAny(job.Title, f.Include) &&
		!containsAny(job.Title, f.Exclude) &&
		containsAny(job.Location, f.Locations)
}

// apply returns only the jobs that pass the filter
func (f Filter) Apply(list []Job) []Job {
	var kept []Job
	for _, job := range list {
		if f.Keep(job) {
			kept = append(kept, job)
		}
	}
	return kept
}

// containsAny reports whether text contains at least one of words.
func containsAny(text string, words []string) bool {
	for _, word := range words {
		if containsWord(text, word) {
			return true
		}
	}
	return false
}
