package main

import (
	"bufio"
	"cmp"
	"fmt"
	"log"
	"maps"
	"os"
	"slices"
	"strconv"
)

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	idCountMap := make(map[string]int)

	for scanner.Scan() {
		id := scanner.Text()

		if _, ok := idCountMap[id]; !ok {
			idCountMap[id] = 1
		} else {
			idCountMap[id] += 1
		}
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	mostCommonIdsSortedCount := slices.SortedFunc(maps.Keys(idCountMap), func(a, b string) int {
		return cmp.Compare(idCountMap[b], idCountMap[a])
	})

	leastCommonIdsSortedCount := slices.SortedFunc(maps.Keys(idCountMap), func(a, b string) int {
		return cmp.Compare(idCountMap[a], idCountMap[b])
	})

	mostCommonIdresult := 1
	leastCommonIdresult := 1

	for i := range 3 {
		idNumber, err := strconv.Atoi(mostCommonIdsSortedCount[i])
		if err != nil {
			log.Fatal(err)
		}
		mostCommonIdresult *= idNumber
	}

	for i := range 3 {
		idNumber, err := strconv.Atoi(leastCommonIdsSortedCount[i])
		if err != nil {
			log.Fatal(err)
		}
		leastCommonIdresult *= idNumber
	}

	fmt.Println("Most Common IDs result", mostCommonIdresult)
	fmt.Println("Least Common IDs result", leastCommonIdresult)

}
