package main

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

func main() {
	fmt.Println("Day 1 is Ready!")
	data, err := os.ReadFile("input.txt")

	if err != nil {
		panic(err)
	}

	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	idcounts := make(map[string]int)

	for _, line := range lines {
		idcounts[line]++
	}

	var keys []string
	for id := range idcounts {
		keys = append(keys, id)
	}

	sort.Slice(keys, func(i, j int) bool {
		return idcounts[keys[i]] > idcounts[keys[j]]
	})

	for _, id := range keys[:3] {
		fmt.Println(id, idcounts[id])
	}

	total := 1

	for _, id := range keys[:3] {
		num, err := strconv.Atoi(id)
		if err != nil {
			panic(err)
		}
		total = total * num
	}

	fmt.Println("Most Common:", total)
	total = 1
	for _, id := range keys[len(keys)-3:] {
		num, err := strconv.Atoi(id)
		if err != nil {
			panic(err)
		}
		total = total * num
	}

	fmt.Println("Least Common:", total)
}
