package main

import (
	"encoding/json"
	"log"
	"os"
)

// writes states to incomingJsons (from poll.go) (the jsons are incomplete so we will complete them and then send them to outgoingJsons for you guys to use [i think])
func WriteStates(states []FlightState, flights []Flight) {

	if err := os.MkdirAll("incomingJsons", 0755); err != nil {
		log.Println("Failed to create directory:", err)
		return
	}

	data, err := json.MarshalIndent(states, "", "  ")
	if err != nil {
		log.Println("Marshal error:", err)
		return
	}

	if err := os.WriteFile("incomingJsons/fs.json", data, 0644); err != nil {
		log.Println("Write error:", err)
	}
}
