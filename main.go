package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

type weatherStation struct {
	city string
	temp int16
}

func main() {
	var weatherList []string

	file, err := os.ReadFile("weather_stations.csv")
	if err != nil {
		log.Fatal(err)
	}
	/* */
	weatherList = append(weatherList, string(file))
	parts := strings.Split(string(file), ";")
	fmt.Println(parts)
}
