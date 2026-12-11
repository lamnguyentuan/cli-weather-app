# cli-weather-app

A small command-line weather app written in Go. It fetches the current weather and a short hourly forecast for **Ho Chi Minh City** from the free [Open-Meteo](https://open-meteo.com/) API (no API key required) and prints it in the terminal, with colour highlights for hot or windy hours.

## Features

- Current time, temperature (°C) and wind speed
- Forecast for the next 5 hours: temperature, relative humidity and wind speed
- Colour-coded output:
  - **Red**: temperature ≥ 32 °C
  - **Bold cyan**: wind speed > 10 km/h
  - Default colour otherwise
- No API key or account needed

## Requirements

- [Go](https://go.dev/dl/) 1.20 or newer
- Internet connection

## Installation

```bash
git clone https://github.com/lamnguyentuan/cli-weather-app.git
cd cli-weather-app
go mod tidy
```

If the repo has no `go.mod` yet, create one first:

```bash
go mod init github.com/lamnguyentuan/cli-weather-app
go mod tidy
```

## Usage

Run directly:

```bash
go run .
```

Or build a binary:

```bash
go build -o weather
./weather
```

## Example output

```
Ho Chi Minh
The current weather is:
Time, Temperature, Win Speed
14:00, 33.2C, 8.5
Weather in the next 5 hours is:
Time, Temparature, Relative Humidity, Win Speed
15:00, 33.8C, 58, 9.1
16:00, 32.9C, 62, 11.4
17:00, 31.5C, 66, 7.2
18:00, 30.1C, 71, 5.8
19:00, 29.4C, 74, 4.9
```

(Values are illustrative. Real output is coloured in your terminal.)

## How it works

1. Sends a `GET` request to the Open-Meteo forecast endpoint with the coordinates of Ho Chi Minh City (`latitude=10.8231`, `longitude=106.6297`), the `Asia/Ho_Chi_Minh` timezone and `forecast_hours=6`.
2. Decodes the JSON response into a `Weather` struct.
3. Prints the current conditions, then loops over the hourly data (skipping the current hour) and prints each row, coloured by the rules above.

## Changing the location

Edit the URL in `main.go` and change the `latitude`, `longitude` and `timezone` query parameters, for example:

```
https://api.open-meteo.com/v1/forecast?latitude=21.0285&longitude=105.8542&current=temperature_2m,wind_speed_10m&hourly=temperature_2m,relative_humidity_2m,wind_speed_10m&timezone=Asia/Bangkok&forecast_hours=6
```

To change how many hours are shown, adjust `forecast_hours` (the program prints `forecast_hours - 1` rows).

## Dependencies

- [`github.com/fatih/color`](https://github.com/fatih/color) for coloured terminal output
- Go standard library: `net/http`, `encoding/json`, `io`, `strings`, `fmt`

## Data source

Weather data by [Open-Meteo.com](https://open-meteo.com/), licensed under [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).

## License

Add a license of your choice (for example MIT) in a `LICENSE` file.
