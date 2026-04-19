package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Fehler: Keinen Username angegeben")
		os.Exit(1)
	}
	username := os.Args[1]

	resp, err := http.Get("https://api.github.com/users/" + username + "/events")
	if err != nil {
		fmt.Println("Fehler", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200{
		fmt.Println("Username fehler, überprüfe ob es der richtige war")
		os.Exit(1)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("Fehler:", err)
		os.Exit(1)
	}

	var events []Event
	err1 := json.Unmarshal(body, &events)
	if err1 != nil {
		fmt.Println("Fehler:", err1)
		os.Exit(1)
	}

	printEvents(events)
}
