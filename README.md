# Weather Forecast CLI App

A simple Weather Forecast Command Line Application built using Go and WeatherAPI.

This project fetches real-time weather data using an external API and displays weather information directly in the terminal.

---

# Features

- Real-time weather information
- Search weather by city name
- Temperature display in Celsius
- Humidity information
- Weather condition display
- API integration using Go
- JSON parsing
- CLI-based interface
- Error handling

---

# Technologies Used

- Go (Golang)
- WeatherAPI
- net/http
- encoding/json
- fmt

---

# Project Structure

```txt
weather-forecast/
│
├── main.go
└── README.md
```

---

# API Used

https://www.weatherapi.com/

---

# Installation

Clone the repository:

```bash
git clone <your-repository-url>
```

Move into the project folder:

```bash
cd weather-forecast
```

Run the application:

```bash
go run main.go
```

---

# Example Output

```txt
Enter city name: Mumbai

Weather Report
-------------------
City: Mumbai
Country: India
Temperature: 33.2 °C
Humidity: 59 %
Condition: Partly cloudy
```

---

# Learning Outcomes

This project helped in learning:

- API integration in Go
- HTTP GET requests
- Working with JSON data
- Structs and nested structs
- Error handling
- CLI application development
- Reading API responses
- JSON decoding using encoding/json
- Using external APIs in backend development

---

# Future Improvements (FI)

- 5-day weather forecast
- Wind speed information
- UV index
- Weather icons
- Multiple city support
- Better terminal UI
- Colored output
- Save recent searches
- Convert into web application
- Docker support

---

# Author

Kalla Sai Suraj
