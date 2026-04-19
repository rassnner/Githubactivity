package main

import (
	"fmt"
)

type Event struct {
	Type      string  `json:"type"`
	CreatedAt string  `json:"created_at"`
	Repo      Repo    `json:"repo"`
	Payload   Payload `json:"payload"`
}

type Repo struct {
	Name string `json:"name"`
}

type Payload struct {
	RepoId int `json:"repository_id"`
}

func printEvents(events []Event){
	pushCount := map[string]int{}

	for _, event := range events {
    if event.Type == "PushEvent" {
        pushCount[event.Repo.Name]++
    }
	}

	fmt.Println("Output:")
  for repoName, count := range pushCount {
    fmt.Println("- Hat", count, "commit/s gepusht in", repoName)
  }

	for _, event := range events {
		message := ""
		switch event.Type {
		case "PushEvent":

		case "CreateEvent":
			message = "Hat das Repo erstellt " + event.Repo.Name
		case "WatchEvent":
  	  message = "Hat das Repo gestarrt " + event.Repo.Name
		case "IssuesEvent":
			message = "Hat ein Issue geöffnet in " + event.Repo.Name
		case "IssueCommentEvent":
			message = "Hat ein Issue kommentiert in " + event.Repo.Name
		case "PullRequestEvent":
			message = "Hat einen Pull Request erstellt in " + event.Repo.Name
		case "DeleteEvent":
			message = "Hat einen Branch/Tag gelöscht in" + event.Repo.Name
		default:
		}
		if message != ""{
			fmt.Println("-", message)
		}
	}
}
