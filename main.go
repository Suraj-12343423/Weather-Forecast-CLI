package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

const apiKey = "your_key"

type WeatherResponse struct {
	Location struct {
		Name    string `json:"name"`
		Country string `json:"country"`
	} `json:"location"`

	Current struct {
		TempC    float64 `json:"temp_c"`
		Humidity int     `json:"humidity"`

		Condition struct {
			Text string `json:"text"`
		} `json:"condition"`
	} `json:"current"`
}

func main() {

	var city string

	fmt.Print("Enter city name: ")
	fmt.Scanln(&city)

	url := fmt.Sprintf(
		"https://api.weatherapi.com/v1/current.json?key=%s&q=%s",
		apiKey,
		city,
	)

	response, err := http.Get(url)

	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	defer response.Body.Close()

	fmt.Println("Status:", response.Status)

	body, _ := io.ReadAll(response.Body)

	var weather WeatherResponse

	err = json.Unmarshal(body, &weather)

	if err != nil {
		fmt.Println("Error decoding JSON:", err)
		return
	}

	fmt.Println("\nWeather Report")
	fmt.Println("-------------------")
	fmt.Println("City:", weather.Location.Name)
	fmt.Println("Country:", weather.Location.Country)
	fmt.Println("Temperature:", weather.Current.TempC, "°C")
	fmt.Println("Humidity:", weather.Current.Humidity, "%")
	fmt.Println("Condition:", weather.Current.Condition.Text)
}
