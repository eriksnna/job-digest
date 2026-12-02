package jobs

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// one job posting
type Job struct {
	Title    string `json:"title"`
	Company  string `json:"company_name"`
	Location string `json:"candidate_required_location"`
	URL      string `json:"url"`
}

// remotiveResponse matches the outer shape of Remotive's JSON
type remotiveResponse struct {
	Jobs []Job `json:"jobs"`
}

const remotiveURL = "https://remotive.com/api/remote-jobs"

// FetchRemotive downloads the current jobs from Remotive
func FetchRemotive() ([]Job, error) {
	client := http.Client{Timeout: 15 * time.Second}

	resp, err := client.Get(remotiveURL)
	if err != nil {
		return nil, fmt.Errorf("calling Remotive: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status from Remotive: %s", resp.Status)
	}

	var data remotiveResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, fmt.Errorf("reading Remotive JSON: %w", err)
	}
	return data.Jobs, nil
}
