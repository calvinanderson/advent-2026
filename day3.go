package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

type TreeRow map[int]bool
type TreeMap map[int]TreeRow

func dayThree() {

	// tests
	fmt.Printf("\n day 3 test 1: %v", analyseSquares(parseMapFromFile("./day-3-test-1.txt")))
	fmt.Printf("\n day 3 test 2: %v", analyseSquares(parseMapFromFile("./day-3-test-2.txt")))
	fmt.Printf("\n day 3 test 3: %v", analyseSquares(parseMapFromFile("./day-3-test-3.txt")))
	fmt.Printf("\n day 3 test 4: %v", analyseSquares(parseMapFromFile("./day-3-test-4.txt")))
	fmt.Printf("\n day 3 real file: %v\n", analyseSquares(parseMapFromFile("./day-3-input.txt")))

}

func analyseSquares(treeMap TreeMap) int {
	ret := 0
	for row, line := range treeMap {
		for col := range line {
			if treeMap[row][col] { // only check fields that it is possible to have a square with
				// count back to find the same coordinates up and left of this tree and see if all four of the corners is true
				ptrRow := row
				ptrCol := col
				for ptrRow > 0 && ptrCol > 0 { // go diagonally up until either reach 0,
					ptrCol--
					ptrRow--
					if treeMap[row][ptrCol] && treeMap[ptrRow][ptrCol] && treeMap[ptrRow][col] {
						ret++
					}
				}
			}
		}
	}
	return ret

}
func parseMapFromFile(fname string) TreeMap {
	// read the file
	file, err := os.Open(fname)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	// treeMap will look like this treeMap[0] = row{0:false, 1:true... etc}

	// go through each line
	scanner := bufio.NewScanner(file)
	i := 0 // index

	treeMap := TreeMap{}
	expectedLen := 0
	for scanner.Scan() {
		mapLine := scanner.Text()
		if i == 0 {
			// get the expected length to make sure this is a rectangle or square
			expectedLen = len(mapLine)
		} else {
			if len(mapLine) != expectedLen {
				log.Fatal("unexpected len for map line")
			}
		}

		// init the row
		treeMap[i] = TreeRow{}
		// scan each line of the string
		for ii, char := range mapLine {
			switch char {
			case '.':
				treeMap[i][ii] = false
			case '#':
				treeMap[i][ii] = true
			default:
				log.Fatal("unepected char: ", char)
			}

		}
		i++
	}
	err = scanner.Err()
	if err != nil {
		log.Fatal(err)
	}
	return treeMap
}
