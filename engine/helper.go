package main

// Required by the contract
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

// Required by the contract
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

// required for the API response
type Aircraft struct {
	Type                                string `json:"type"`
	Icao_type                           string `json:"icao_type"`
	Manufacturer                        string `json:"manufacturer"`
	Mode_s                              string `json:"mode_s"`
	Registration                        string `json:"registration"`
	Registered_owner_country_iso_name   string `json:"registered_owner_country_iso_name"`
	Registered_owner_country_name       string `json:"registered_owner_country_name"`
	Registered_owner_operator_flag_code string `json:"registered_owner_operator_flag_code"`
	Registered_owner                    string `json:"registered_owner"`
	Url_photo                           string `json:"url_photo"`
	Url_photo_thumbnail                 string `json:"url_photo_thumbnail"`
}

// required for the API response
type Airline struct {
	Name        string `json:"name"`
	Icao        string `json:"icao"`
	Iata        string `json:"iata"`
	Country     string `json:"country"`
	Country_iso string `json:"country_iso"`
	Callsign    string `json:"callsign"`
}

// required for the API response
type Airport struct {
	Country_iso_name string  `json:"country_iso_name"`
	Country_name     string  `json:"country_name"`
	Elevation        int     `json:"elevation"`
	Iata_code        string  `json:"iata_code"`
	Icao_code        string  `json:"icao_code"`
	Latitude         float64 `json:"latitude"`
	Longitude        float64 `json:"longitude"`
	Municipality     string  `json:"municipality"`
	Name             string  `json:"name"`
}

type Flightroute struct {
	Callsign      string  `json:"callsign"`
	Callsign_icao string  `json:"callsign_icao"`
	Callsign_iata string  `json:"callsign_iata"`
	Airline       Airline `json:"airline"`
	Origin        Airport `json:"origin"`
	Midpoint      Airport `json:"midpoint"`
	Destination   Airport `json:"destination"`
}

// wrapper for API response
type Response struct {
	Aircraft    Aircraft    `json:"aircraft"`
	Flightroute Flightroute `json:"flightroute"`
}

// Type returned by API
type ADSBDBResponse struct {
	Response `json:"response"`
}
