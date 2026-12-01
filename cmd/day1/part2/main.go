package main

import (
	"fmt"
	"log"
	"math"
	"os"
	"strconv"
	"strings"
)

func main() {
	input, err := os.ReadFile("/Users/bruno/Downloads/aoc_inputs_2026/day1.txt")

	if err != nil {
		log.Fatal(err)
	}

	counts := map[int]int{}

	for _, field := range strings.Fields(string(input)) {
		number, err := strconv.Atoi(field)

		if err != nil {
			log.Fatal(err)
		}

		counts[number]++
	}

	result := 1

	for range 3 {
		minNumber := math.MaxInt
		minCount := math.MaxInt

		for number, count := range counts {
			if count < minCount || (count == minCount && number < minNumber) {
				minNumber, minCount = number, count
			}
		}

		result *= minNumber
		delete(counts, minNumber)
	}

	fmt.Println("result:", result)
}
