package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

func main() {
	file, err := os.ReadFile("weather_stations.csv")
	if err != nil {
		log.Fatal(err)
	}

	lines := strings.Split(string(file), "\n")

	cities := make(map[string][]float64)

	for _, line := range lines {
		parts := strings.Split(line, ";")
		if len(parts) < 2 {
			continue
		}

		city := strings.TrimSpace(parts[0])
		tempStr := strings.TrimSpace(parts[1])

		temp, err := strconv.ParseFloat(tempStr, 64)
		if err != nil {
			continue
		}

		cities[city] = append(cities[city], temp)
	}

	for city, temps := range cities {
		fmt.Println(city, ":", temps)
	}
}
