package main

type FlightState struct {
	ICAO24          string  `json:"icao24"`
	Callsign        string  `json:"callsign"`
	FlightNumber    string  `json:"flight_number"`
	Registration    string  `json:"registration"`
	Lat             float64 `json:"lat"`
	Lon             float64 `json:"lon"`
	AltitudeM       int     `json:"altitude_m"`
	GroundSpeedMps  float64 `json:"ground_speed_mps"`
	HeadingDeg      int     `json:"heading_deg"`
	VerticalRateMps float64 `json:"vertical_rate_mps"`
	OnGround        bool    `json:"on_ground"`
	Origin          string  `json:"origin"`
	Destination     string  `json:"destination"`
	UpdatedAt       string  `json:"updated_at"`
	Source          string  `json:"source"`
}

type Flight struct {
	FlightNumber              string `json:"flight_number"`
	Date                      string `json:"date"`
	Origin                    string `json:"origin"`
	Destination               string `json:"destination"`
	ScheduledDeparture        string `json:"scheduled_departure"`
	ScheduledArrival          string `json:"scheduled_arrival"`
	AirlineEstimatedDeparture string `json:"airline_estimated_departure"`
	AirlineEstimatedArrival   string `json:"airline_estimated_arrival"`
	ActualDeparture           string `json:"actual_departure"`
	ActualArrival             string `json:"actual_arrival"`
	Registration              string `json:"registration"`
	InboundFlightNumber       string `json:"inbound_flight_number"`
	Status                    string `json:"status"`
}
