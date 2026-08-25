package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

type Stat struct {
	Min   float64
	Max   float64
	Sum   float64
	Count int
}

func main() {
	file, err := os.ReadFile("weather_stations.csv")
	if err != nil {
		log.Fatal(err)
	}

	lines := strings.Split(string(file), "\n")

	cities := make(map[string]Stat)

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

		stat, exist := cities[city]

		if !exist {
			stat.Min = temp
			stat.Max = temp

		} else {
			if temp < stat.Min {
				stat.Min = temp
			}
			if temp > stat.Max {
				stat.Max = temp
			}
		}
		stat.Sum += temp
		stat.Count++

		cities[city] = stat
	}

	for city, stat := range cities {
		mean := stat.Sum / float64(stat.Count)

		fmt.Printf(
			"%s=%.1f/%.1f/%.1f\n",
			city,
			stat.Min,
			mean,
			stat.Max,
		)
	}
}
