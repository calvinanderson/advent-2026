package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"sort"
	"strconv"
	"strings"
)

func main() {
	dayOne()

	var instructions = "rygvvyyroyyoyggoyrryyyooorrrorovyryyvvvggygyryggyygvyggovogyoyrrrvgyyyogyvyyggvgrgryoygryorrroooyryogovyyyvgvoyoyrryyggrrvggyrogyvrgyoygvovvovvoyvrgrogoogrygvrgooyyrggvgyvvyoyggogogoyovroovovyrvrooyrgoggooyoyrrryygooyyoygrygvygvrooyvooogoyyyrogrrryvvoroyygyyygrryggryyrrroyogovoooyvyyooyyoooovvvyvoyryrrgyogorooooyryovygvvvorogrogogoyggvyvyyvovoggyoorvrvgoggoyrgygvggvrvygvyyvggvoogvrggrgyyroogooyoorgrovrggooggryovyyrorrvryrygorrgrrryooovorovvyryvyoooggovrggogoooyygvoyrgygygyrorogyovryoovroogogrrgryrogyvgryyyoyyyggggogrygvygvgryroovgogroovgrogyvyryggvvgrvrrgvryryrvgygyyoyooyvvygyvyrgvgyggoooovrroyvyoovyyggoggovovgooyrogoyorvyogygorgroyvoyoyygyryrrgyrygyogyyggorgoooorrorvrggyoogyvovogovygyygvorggyggrrgyyvvovgrryoggyggrogoyvgvyyrrgvgovryogyryyyyyyrvyvyvyygygyroovoyyrroryrvvvryrygogyovroyvgyrrryvgvogvyvgrooyrryyygyyyyygvvyygovororgvgvoorgyyggoyyvgyrvrvgyyrvgyoygvvrgygoygryorgyvoygyyrrvyyoygyryogogggvvogvgygrygogovrvvogvrrygooggvroygyoyoryygorvovgrrygvgyoyovggoogyrryrgvvyrvgoyyovoyoyrooyoyyyyovyrgyorvgovyygyyoooyovvyoyoorroryrygyooryyyvrovooyrr"
	fmt.Printf("\nday 2 answer 1: %v\n", dayTwo("roygbv", instructions))

	fmt.Printf("\nday 2.5 answer 1: %v\n", dayTwoAgain("roygbv", instructions))
}

func dayOne() {
	// get day 1 input
	file, err := os.Open("./day-1-input.txt")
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

func dayTwo(pattern, instructions string) (answer uint64) {
	roadRoadString := pattern + pattern
	lastPointer := 0
	for _, tgt := range instructions {
		remain := roadRoadString[lastPointer+1:] // slice the string from the last pointer position
		travelled := strings.IndexRune(remain, tgt)
		if travelled == -1 {
			panic("invalid ")
		}
		answer += uint64(travelled) + 1 // add one here as a distance of 0 still means 1 step between to chars

		lastPointer = strings.IndexRune(pattern, tgt) // e.g. if this was a g, the last pointer would be at position 3
	}
	return
}

func dayTwoAgain(pattern, instructions string) (answer uint64) {
	counts := map[string]int{
		"r": 0,
		"o": 0,
		"y": 0,
		"g": 0,
		"b": 0,
		"v": 0,
	}
	for _, tgt := range instructions {
		_, ok := counts[string(tgt)]
		if !ok {
			panic("unxpected char")
		}
		counts[string(tgt)]++
	}
	// roygbv roygbv

	// greedy would be rvbgyo - hardcode this shit in here
	instructions2 := ""
	r := 0
	for r < counts["r"] {
		instructions2 = instructions2 + "r"
		r++
	}
	r = 0
	for r < counts["v"] {
		instructions2 = instructions2 + "v"
		r++
	}
	r = 0
	for r < counts["b"] {
		instructions2 = instructions2 + "b"
		r++
	}
	r = 0
	for r < counts["g"] {
		instructions2 = instructions2 + "g"
		r++
	}
	r = 0
	for r < counts["y"] {
		instructions2 = instructions2 + "y"
		r++
	}
	r = 0
	for r < counts["o"] {
		instructions2 = instructions2 + "o"
		r++
	}

	//puke

	return dayTwo(pattern, instructions2)

}
