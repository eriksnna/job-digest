package main

import (
	"fmt"
	"os"

	"github.com/eriksnna/job-digest/jobs"
)

func main() {
	list, err := jobs.FetchRemotive()
	if err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}

	fmt.Printf("%d jobs from Remotive (https://remotive.com)\n\n", len(list))
	for i, job := range list {
		fmt.Printf("%2d. %s - %s (%s)\n	%s\n", i+1, job.Title, job.Company, job.Location, job.URL)
	}
}
