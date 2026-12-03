package jobs

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
)

// Seen is the set of job URLs that were already shown
type Seen map[string]bool

// LoadSeen reads the seen jobs from path
// a missing file is not an error: it means nothing was seen yet
func LoadSeen(path string) (Seen, error) {
	seen := Seen{}

	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return seen, nil
	}
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", path, err)
	}

	if err := json.Unmarshal(data, &seen); err != nil {
		return nil, fmt.Errorf("parsing %s: %w", path, err)
	}
	return seen, nil
}

// Save writes the seen jobs to path
func (s Seen) Save(path string) error {
	data, err := json.MarshalIndent(s, "", " ")
	if err != nil {
		return fmt.Errorf("encoding seen jobs: %w", err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("writing %s: %w, ", path, err)
	}
	return nil
}

// New returns the jobs in list that were not seen before
// and marks them as seen

func (s Seen) New(list []Job) []Job {
	var fresh []Job
	for _, job := range list {
		if !s[job.URL] {
			fresh = append(fresh, job)
			s[job.URL] = true
		}
	}
	return fresh
}
