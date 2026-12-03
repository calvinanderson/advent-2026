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

	// fmt.Printf("\n day 3 test 1: %v", analyseSquares(parseMapFromFile("./data/day-3-test-1.txt")))
	// fmt.Printf("\n day 3 test 2: %v", analyseSquares(parseMapFromFile("./data/day-3-test-2.txt")))
	// fmt.Printf("\n day 3 test 3: %v", analyseSquares(parseMapFromFile("./data/day-3-test-3.txt")))
	// fmt.Printf("\n day 3 test 4: %v", analyseSquares(parseMapFromFile("./data/day-3-test-4.txt")))
	// fmt.Printf("\n day 3 real file: %v\n", analyseSquares(parseMapFromFile("./data/day-3-input.txt")))

	//include rotation
	// should be one
	fmt.Printf("\n day 3.5 test-1-1: %v\n", analyseSquaresPlusRotation(parseMapFromFile("./data/day-3-5-test-1-1.txt")))
	fmt.Printf("\n day 3.5 test-1-2: %v\n", analyseSquaresPlusRotation(parseMapFromFile("./data/day-3-5-test-1-2.txt")))
	fmt.Printf("\n day 3.5 test-1-3: %v\n", analyseSquaresPlusRotation(parseMapFromFile("./data/day-3-5-test-1-3.txt")))
	fmt.Printf("\n day 3.5 test-1-4: %v\n", analyseSquaresPlusRotation(parseMapFromFile("./data/day-3-5-test-1-4.txt")))

	fmt.Printf("\n should be 6")
	fmt.Printf("\n day 3.5 test-2: %v\n", analyseSquaresPlusRotation(parseMapFromFile("./data/day-3-5-test-2.txt")))

	fmt.Printf("\n should be 5")
	fmt.Printf("\n day 3.5 test-3: %v\n", analyseSquaresPlusRotation(parseMapFromFile("./data/day-3-5-test-3.txt")))

	fmt.Printf("\n should be 196")
	fmt.Printf("\n day 3.5 test-4: %v\n", analyseSquaresPlusRotation(parseMapFromFile("./data/day-3-5-test-4.txt")))

	fmt.Printf("\n day 3.5: %v\n", analyseSquaresPlusRotation(parseMapFromFile("./data/day-3-input.txt")))

}

func analyseSquares(treeMap TreeMap) int {
	ret := 0
	for row, line := range treeMap {
		for col, isTree := range line {
			if !isTree {
				continue
			}
			// count back to find the same coordinates up and left of this tree and see if all four of the corners is true
			ptrRow := row
			ptrCol := col
			for ptrRow > 0 && ptrCol > 0 { // go diagonally up and left until either reach 0,
				ptrCol--
				ptrRow--
				if treeMap[row][ptrCol] && treeMap[ptrRow][ptrCol] && treeMap[ptrRow][col] {
					ret++
				}
			}
		}
	}
	return ret
}

func analyseSquaresPlusRotation(treeMap TreeMap) int {
	ret := 0
	for row, line := range treeMap {
		for col, isTree := range line {
			if !isTree {
				continue
			}
			// count back to find the same coordinates up and left of this tree and see if all four of the corners is true
			ptrRow := row
			ptrCol := col
			// this checks squares on a strict grid
			for ptrRow > 0 && ptrCol > 0 { // go diagonally up and left until either reach 0,
				ptrCol--
				ptrRow--
				if treeMap[row][ptrCol] && treeMap[ptrRow][ptrCol] && treeMap[ptrRow][col] {
					ret++
				}
			}

			/*
				   col: 0 1 2 3 4
				row 0:  . . . . .
				row 1:  # . . # .
				row 2:  . . . . .
				row 3:  . . . . .
				row 4:  # . . # .

				   col: 0 1 2 3 4
				row 0:  . # . . .
				row 1:  . . . . #
				row 2:  . . . . .
				row 3:  # . . . .
				row 4:  . . . # .
			*/

			// this checks rotated squares, with this tree as the bottom corner anchor
			// walk along the vectors and check each point a tree could be

			// quick reference
			// up left corner:  row-up : col-left)
			// up right corner: row-left : col+up
			// top corner:      rowup-left : colleft+up

			// chcekc against bounding box violations
			for left := 1; left <= col; left++ {

				// start at 1 or this could also coulnt the squares above
				// TODO: above and below could be merged by too lazy rn
				for up := 1; row-up-left >= 0 && col+up < len(line); up++ {

					if treeMap[row-up][col-left] && treeMap[row-left][col+up] && treeMap[row-up-left][col-left+up] {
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
