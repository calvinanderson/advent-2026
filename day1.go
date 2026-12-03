package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"sort"
	"strconv"
)

func dayOne() {
	// get day 1 input
	file, err := os.Open("./data/day-1-input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()
	idList := make(map[int]int, 0)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lineInt, err := strconv.Atoi(scanner.Text())
		if err != nil {
			log.Fatal(err)
		}
		idList[lineInt]++
	}
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
	keys := make([]int, 0, len(idList))
	for k := range idList {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		return idList[keys[i]] > idList[keys[j]]
	})
	// so fucking cheesy
	fmt.Println("answer 1", keys[0]*keys[1]*keys[2])
	l := len(keys) - 1
	fmt.Println("answer 2", keys[l]*keys[l-1]*keys[l-2])
}
