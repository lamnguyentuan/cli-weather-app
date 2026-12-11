package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/fatih/color"
)

type Weather struct {
	Timezone string `json:"timezone"`
	Current  struct {
		Time          string  `json:"time"`
		Temparature2m float64 `json:"temperature_2m"`
		WinSpeed10m   float64 `json:"wind_speed_10m"`
	} `json:"current"`
	Hourly struct {
		Time               []string  `json:"time"`
		Temparature2m      []float64 `json:"temperature_2m"`
		RelativeHumidity2m []int64   `json:"relative_humidity_2m"`
		WinSpeed10m        []float64 `json:"wind_speed_10m"`
	} `json:"hourly"`
}

func main() {
	res, err := http.Get("https://api.open-meteo.com/v1/forecast?latitude=10.8231&longitude=106.6297&current=temperature_2m,wind_speed_10m&hourly=temperature_2m,relative_humidity_2m,wind_speed_10m&timezone=Asia/Ho_Chi_Minh&forecast_hours=6")
	if err != nil {
		panic(err)
	}

	defer res.Body.Close()
	if res.StatusCode != 200 {
		panic("Can not GET Open-Meteo API")
	}
	body, err := io.ReadAll(res.Body)

	//fmt.Println(string(body))

	var weather Weather
	err = json.Unmarshal(body, &weather)
	if err != nil {
		panic(err)
	}

	location := weather.Timezone

	for i := 0; i < len(location); i++ {
		if location[i] == '/' {
			location = location[i+1:]
			break
		}
	}
	location = strings.ReplaceAll(location, "_", " ")
	fmt.Println(location)

	time, temparature, winSpeed := weather.Current.Time, weather.Current.Temparature2m, weather.Current.WinSpeed10m
	time = time[11:]
	fmt.Println("The current weather is:\nTime, Temperature, Win Speed")
	fmt.Printf("%s, %.1fC, %.1f\n", time, temparature, winSpeed)
	fmt.Println("Weather in the next 5 hours is:\nTime, Temparature, Relative Humidity, Win Speed")

	for i := 1; i < len(weather.Hourly.RelativeHumidity2m); i++ {
		time5, temperature5, humidity5, winSpeed5 := weather.Hourly.Time[i], weather.Hourly.Temparature2m[i], weather.Hourly.RelativeHumidity2m[i], weather.Hourly.WinSpeed10m[i]
		time5 = time5[11:]
		message := fmt.Sprintf("%s, %.1fC, %d, %.1f\n", time5, temperature5, humidity5, winSpeed5)
		switch {
		case temperature5 >= 32:
			color.Red(message)
		case winSpeed5 > 10:
			cyan := color.New(color.FgCyan, color.Bold)
			cyan.Print(message)
		default:
			fmt.Print(message)
		}

	}

}
