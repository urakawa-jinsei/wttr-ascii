package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Weather API response structure
type Weather struct {
	CurrentCondition []struct {
		TempC       string `json:"temp_C"`
		WeatherDesc []struct {
			Value string `json:"value"`
		} `json:"weatherDesc"`
	} `json:"current_condition"`
	NearestArea []struct {
		AreaName []struct {
			Value string `json:"value"`
		} `json:"areaName"`
	} `json:"nearest_area"`
}

// ASCII Art for different weather conditions
var weatherArt = map[string]string{
	"Sunny": `
      \   /
       .-.
    -- (   ) --
       \
      /   \
	`,
	"Partly cloudy": `
       .-.
    .-(   ).
   (     __)
  (__ .----)
	`,
	"Cloudy": `
      .--.
   .-(    ).
  (____.___
	`,
	"Overcast": `
      .--.
   .-(    ).
  (____.___
	`,
	"Mist": `
 _ - _ - _ - 
  _ - _ - _ 
 _ - _ - _ - 
	`,
	"Patchy rain": `
      .--.
   .-(    ).
  (____.___
   ‚ ʻ ‚ ʻ
  ʻ ‚ ʻ ‚
	`,
	"Rain": `
      .--.
   .-(    ).
  (____.___
   ʻ‚ʻ‚ʻ‚ʻ‚
  ‚ʻ‚ʻ‚ʻ‚ʻ
	`,
	"Snow": `
      .--.
   .-(    ).
  (____.___
   * * * *
  * * * * 
	`,
	"default": `
¯\_(ツ)_/¯
	`,
}

func getWeather(location string) (*Weather, error) {
	res, err := http.Get("https://wttr.in/" + location + "?format=j1")
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if res.StatusCode != 200 {
		return nil, fmt.Errorf("weather API returned status code %d", res.StatusCode)
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	var weather Weather
	if err := json.Unmarshal(body, &weather); err != nil {
		return nil, err
	}
	return &weather, nil
}

func getArtForWeather(description string) string {
	for key, art := range weatherArt {
		if strings.Contains(description, key) {
			return art
		}
	}
	return weatherArt["default"]
}

func main() {
	// --- Get Location from Args ---
	var location string
	if len(os.Args) > 1 {
		location = os.Args[1]
	} else {
		location = "Tokyo" // Default location
	}

	// --- Styles ---
	style := lipgloss.NewStyle().
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("63")).
		PaddingTop(1).
		PaddingBottom(1).
		PaddingLeft(2).
		PaddingRight(2)

	artStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("202"))
	tempStyle := lipgloss.NewStyle().Bold(true)
	descStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("240"))

	// --- Get Weather ---
	weather, err := getWeather(location)
	if err != nil {
		fmt.Printf("Error getting weather for %s: %v\n", location, err)
		os.Exit(1)
	}

	if len(weather.CurrentCondition) == 0 {
		fmt.Println("Could not get current weather conditions.")
		os.Exit(1)
	}

	// --- Data ---
	condition := weather.CurrentCondition[0]
	area := weather.NearestArea[0].AreaName[0].Value
	desc := condition.WeatherDesc[0].Value
	temp := condition.TempC + "°C"
	art := getArtForWeather(desc)

	// --- Render ---
	artPart := artStyle.Render(art)
	infoPart := fmt.Sprintf("%s\n%s\n%s",
		area,
		tempStyle.Render(temp),
		descStyle.Render(desc),
	)

	output := lipgloss.JoinHorizontal(lipgloss.Top, artPart, "   ", infoPart)

	fmt.Println(style.Render(output))
}
