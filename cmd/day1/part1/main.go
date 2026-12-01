package main

import (
	"fmt"
	"log"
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
		maxNumber := 0
		maxCount := 0

		for number, count := range counts {
			if count > maxCount || (count == maxCount && number > maxNumber) {
				maxNumber, maxCount = number, count
			}
		}

		result *= maxNumber
		delete(counts, maxNumber)
	}

	fmt.Println("result:", result)
}
