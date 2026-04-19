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

  for repoName, count := range pushCount {
    fmt.Println("Hat", count, "commits gepusht in", repoName)
  }

	for _, event := range events {
		switch event.Type {
		case "CreateEvent":
			fmt.Println("Hat das Repo erstellt " + event.Repo.Name)
		case "WatchEvent":
  	  fmt.Println("Hat das Repo gestarrt", event.Repo.Name)
		default:
			fmt.Println("Penis")
		}
	}
}
