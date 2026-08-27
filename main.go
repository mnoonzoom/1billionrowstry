package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
)

type Stat struct {
	Min   int
	Max   int
	Sum   int
	Count int
}

func parseTemperature(s string) int {
	sign := 1
	i := 0
	if s[0] == '-' {
		sign = -1
		i++
	}
	result := 0

	for ; i < len(s); i++ {
		if s[i] == '.' {
			continue
		}
		result = result*10 + int(s[i]-'0')
	}
	return result * sign
}
func main() {

	file, err := os.Open("measurements.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()
	cities := make(map[string]Stat)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		idx := strings.IndexByte(line, ';')
		if idx == -1 {
			continue
		}

		city := line[:idx]
		tempStr := line[idx+1:]

		temp := parseTemperature(tempStr)
		stat := cities[city]

		if stat.Count == 0 {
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
		mean := float64(stat.Sum) / float64(stat.Count) / 10

		fmt.Printf(
			"%s=%.1f/%.1f/%.1f\n",
			city,
			float64(stat.Min)/10,
			mean,
			float64(stat.Max)/10,
		)
	}
}
