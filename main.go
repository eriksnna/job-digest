package main

import (
	"fmt"
	"os"

	"github.com/eriksnna/job-digest/jobs"
)

var myFilter = jobs.Filter{
	Include: []string{
		"backend", "back-end", "back end", "api",
		"full stack", "fullstack", "full-stack",
		"devops", "devsecops", "sre", "site reliability", "platform engineer", "security engineer", "cloud",
		"python", "java", "c#", ".net", "asp.net", "golang",
		"software engineer", "software developer", "developer",
	},
	Exclude: []string{
		"senior", "sr.", "lead", "principal", "staff", "manager", "head of", "director", "architect",
		"german-speaking", "french-speaking", "dutch-speaking", "german", "french",
		"sales", "customer service", "customer success", "account executive", "marketing", "recruiter", "content reviewer",
	},
	Locations: []string{
		"worldwide", "anywhere", "latam", "latin america", "south america", "americas", "brazil", "brasil",
		"rio de janeiro", "rj", "italy", "europe",
	},
}

func main() {
	all, err := jobs.FetchRemotive()
	if err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}

	matches := myFilter.Apply(all)

	fmt.Printf("%d of %d jobs match your filter (source: Remotive, https://remotive.com)\n\n", len(matches), len(all))
	for i, job := range matches {
		fmt.Printf("%2d. %s - %s (%s)\n    %s\n", i+1, job.Title, job.Company, job.Location, job.URL)
	}
}
