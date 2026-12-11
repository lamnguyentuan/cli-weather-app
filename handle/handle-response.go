package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
)

func Handle() {
	res, err := http.Get("https://api.open-meteo.com/v1/forecast?latitude=10.8231&longitude=106.6297&current=temperature_2m,wind_speed_10m&hourly=temperature_2m,relative_humidity_2m,wind_speed_10m&timezone=Asia/Ho_Chi_Minh")
	if err != nil {
		panic(err)
	}

	defer res.Body.Close()
	if res.StatusCode != 200 {
		panic("Can not GET Open-Meteo API")
	}
	body, err := io.ReadAll(res.Body)

	fmt.Println(string(body))

	file, err := os.Create("response.json")

	if err != nil {
		panic("Can not create file" + err.Error())
	}
	defer file.Close()

	length, err := file.WriteString(string(body))
	if err != nil {
		panic(err)
	}

	fmt.Printf("Length of file: %d\n", length)

}

func main() {
	Handle()
}
