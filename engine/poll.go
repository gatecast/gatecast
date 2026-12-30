package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"os"
	"strings"
	"time"

	"golang.org/x/oauth2/clientcredentials"
)

const TOKENURL = "https://auth.opensky-network.org/auth/realms/opensky-network/protocol/openid-connect/token"
const APIURL = "https://opensky-network.org/api/states/all"

type apiResponse struct {
	Time   int64   `json:"time"`
	States [][]any `json:"states"`
}

func Poll() {

	// get a config file of the client credentials
	conf := clientcredentials.Config{
		ClientID:     os.Getenv("OPENSKY_CLIENT_ID"),
		ClientSecret: os.Getenv("OPENSKY_CLIENT_SECRET"),
		TokenURL:     TOKENURL,
	}

	client := conf.Client(context.Background())

	// make a ticker that ticks every 1 seconds
	ticker := time.NewTicker(600 * time.Millisecond)
	defer ticker.Stop()

	// make a stop condition
	done := make(chan bool)

	go tick(client, ticker, done)

	// this pauses main execution and lets go func run for however long you put
	time.Sleep(1 * time.Second)

	//once time is up, stop ticker and signal done
	ticker.Stop()
	done <- true
	fmt.Println("Ticker Stopped")
}

func tick(client *http.Client, ticker *time.Ticker, done chan bool) {
	//call the api on time ~= 0 (relative to starting the program)
	api(client)
	// make a func to poll api or finish loop
	go func() {
		for {
			select {
			case <-done:
				return

			case t := <-ticker.C:
				fmt.Println("ticked at time = ", t)
				api(client)
			}
		}

	}()
}

func api(client *http.Client) {
	// build url with box around ohio
	url := APIURL + "?lamin=37.5&lamax=42.0&lomin=-85.0&lomax=-80.5"

	response, err := client.Get(url)
	if err != nil {
		log.Println("API request error: ", err)
		return
	}
	defer response.Body.Close()

	body, err := io.ReadAll(response.Body)
	if err != nil {
		log.Println("Reading response error: ", err)
		return
	}

	fmt.Printf("Status: %v | Bytes received: %d\n", response.Status, len(body))

	states, err := parseStates(body)
	if err != nil {
		log.Println("Parse error: ", err)
		return
	}
	fmt.Printf("Parsed %v live aircraft states\n", len(states))

	var flight = GetFlight(states)

	WriteStates(states, flight)
}

func parseStates(body []byte) ([]FlightState, error) {
	var raw apiResponse
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, err
	}

	states := make([]FlightState, 0, len(raw.States))
	for _, s := range raw.States {
		if len(s) < 12 {
			continue
		}

		//can be found on opensky docs
		icao, _ := s[0].(string)
		callsign, _ := s[1].(string)
		//originCountry, _ := s[2].(string) 			// originCountry
		//timePosition, _ := s[3].(int64) 			    // time of position
		lastContact, _ := s[4].(int64)
		longitude, _ := s[5].(float64)
		lattitude, _ := s[6].(float64)
		baroAltitude, _ := s[7].(float64)
		onGround, _ := s[8].(bool)
		velocity, _ := s[9].(float64)
		trueTrack, _ := s[10].(float64)
		verticalRate, _ := s[11].(float64)
		//sensors, _ := s[12].([]int64)			     	//sensors
		//geoAlt, _ := s[13].(float64)				    //geometric alt
		//squak, _ := s[14].(string)					//squak
		//spi, _ := s[15].(bool)						//spi
		//positionSource, _ := s[16].(int64)			//position source
		//category, _ := s[17].(int64)				    //category of plane

		updatedAt := time.Unix(raw.Time, 0).UTC().Format(time.RFC3339)

		if lastContact > 0 {
			updatedAt = time.Unix(lastContact, 0).UTC().Format(time.RFC3339)
		}

		states = append(states, FlightState{
			ICAO24:          icao,
			Callsign:        strings.TrimSpace(callsign),
			Lon:             longitude,
			Lat:             lattitude,
			AltitudeM:       int(math.Round(baroAltitude)),
			GroundSpeedMps:  velocity,
			HeadingDeg:      int(math.Round(trueTrack)),
			VerticalRateMps: verticalRate,
			OnGround:        onGround,
			UpdatedAt:       updatedAt,
			Source:          "opensky",
		})
	}

	return states, nil
}

func GetFlight(states []FlightState) []Flight {
	flight := make([]Flight, 0)

	for i := range states {
		flightStates := &states[i]

		// skip if no callsign
		if flightStates.Callsign == "" {
			continue
		}

		url := fmt.Sprintf(
			"https://api.adsbdb.com/v0/aircraft/%s?callsign=%s",
			flightStates.ICAO24,
			flightStates.Callsign,
		)

		resp, err := http.Get(url)
		if err != nil {
			log.Println("Request error: ", err)
			continue
		}

		if resp.StatusCode != http.StatusOK {
			log.Printf("ADSBDB error for %s: %s\n",
				flightStates.Callsign, resp.Status)
			resp.Body.Close()
			continue
		}

		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()

		if err != nil {
			log.Println("Read error: ", err)
			continue
		}

		var data ADSBDBResponse

		if err := json.Unmarshal(body, &data); err != nil {
			log.Println("JSON error: ", err)
			continue
		}

		flightStates.Registration = data.Aircraft.Registration
		flightStates.Origin = data.Response.Flightroute.Origin.Iata_code
		flightStates.Destination = data.Response.Flightroute.Destination.Iata_code
		flightStates.FlightNumber = data.Flightroute.Callsign

		f := Flight{
			FlightNumber: flightStates.FlightNumber,
			Origin:       data.Response.Flightroute.Origin.Iata_code,
			Destination:  data.Response.Flightroute.Destination.Iata_code,
			Registration: data.Aircraft.Registration,
		}

		flight = append(flight, f)

		log.Printf("Added flight: %s (%s -> %s)\n",
			f.FlightNumber, f.Origin, f.Destination)
	}

	log.Printf("Successfully retrieved %d flight routes\n", len(flight))
	return flight
}
