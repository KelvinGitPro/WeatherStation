package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// WeatherStation struct with 9 fields
type WeatherStation struct {
	AirTemp       *string
	AirPressure   *string
	Precipitation *string
	WindSpeed     *string
	WindDirection *string
	Humidity      *string
	DewPoint      *string
	SoilMoisture  *string
	CloudCover    *string
}

// Map from ID to key name + pointer
var idToField = map[string]func(ws *WeatherStation) **string{
	"1":  func(ws *WeatherStation) **string { return &ws.AirTemp },
	"2":  func(ws *WeatherStation) **string { return &ws.AirPressure },
	"7":  func(ws *WeatherStation) **string { return &ws.Precipitation },
	"11": func(ws *WeatherStation) **string { return &ws.WindSpeed },
	"12": func(ws *WeatherStation) **string { return &ws.WindDirection },
	"13": func(ws *WeatherStation) **string { return &ws.Humidity },
	"14": func(ws *WeatherStation) **string { return &ws.DewPoint },
	"15": func(ws *WeatherStation) **string { return &ws.SoilMoisture },
	"22": func(ws *WeatherStation) **string { return &ws.CloudCover },
}

// Ordered list for printing
var orderedFields = []struct {
	id   string
	name string
}{
	{"1", "airTemp"},
	{"2", "airPressure"},
	{"7", "precipitation"},
	{"11", "windSpeed"},
	{"12", "windDirection"},
	{"13", "humidity"},
	{"14", "dewPoint"},
	{"15", "soilMoisture"},
	{"22", "cloudCover"},
}

// Initialize a new WeatherStation with all NULL
func NewWeatherStation() WeatherStation {
	return WeatherStation{}
}

// Update a field
func (ws *WeatherStation) Update(id, value string) {
	if fieldFunc, ok := idToField[id]; ok {
		if strings.ToUpper(value) == "NULL" {
			*fieldFunc(ws) = nil
		} else {
			valCopy := value
			*fieldFunc(ws) = &valCopy
		}
	}
}

// Reset all fields to NULL
func (ws *WeatherStation) Clear() {
	*ws = WeatherStation{}
}

// Print state in correct order
func (ws *WeatherStation) Print() {
	for _, field := range orderedFields {
		val := *(idToField[field.id](ws))
		if val == nil {
			fmt.Printf("%s:NULL\n", field.name)
		} else {
			fmt.Printf("%s:%s\n", field.name, *val)
		}
	}
}

func main() {
	fmt.Println("--- Weather Station ---")

	ws := NewWeatherStation()
	scanner := bufio.NewScanner(os.Stdin)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		if line == "" {
			continue
		}

		switch {
		case line == "exit":
			fmt.Println("Exiting...")
			return
		case line == "get":
			ws.Print()
		case line == "clear":
			ws.Clear()
		default:
			// Handle update id,value
			parts := strings.Split(line, ",")
			if len(parts) == 2 {
				id := strings.TrimSpace(parts[0])
				value := strings.TrimSpace(parts[1])
				ws.Update(id, value)
			}
		}
	}
}
