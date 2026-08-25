package main

import (
	"bufio"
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

	file, err := os.Open("weather_stations.csv")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()
	cities := make(map[string]Stat)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.SplitN(line, ";", 2)
		if len(parts) != 2 {
			continue
		}
		city := parts[0]
		tempStr := parts[1]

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
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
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
