package main

import (
	"bufio"
	"fmt"
	"io"
	"iter"
	"log"
	"math/bits"
	"os"
	"strings"
)

type TreeGrid struct {
	bits   []uint64
	width  int
	height int
}

func NewTreeGrid(width, height int) *TreeGrid {
	totalBits := width * height
	numWords := (totalBits + 63) / 64
	return &TreeGrid{
		bits:   make([]uint64, numWords),
		width:  width,
		height: height,
	}
}

func (g *TreeGrid) Set(x, y int, exists bool) {
	if x < 0 || x >= g.width || y < 0 || y >= g.height {
		return
	}
	idx := x + y*g.width
	word, bit := idx/64, uint(idx%64)

	if exists {
		g.bits[word] |= 1 << bit
	} else {
		g.bits[word] &^= 1 << bit
	}
}

func (g *TreeGrid) HasTree(x, y int) bool {
	if x < 0 || x >= g.width || y < 0 || y >= g.height {
		return false
	}
	idx := x + y*g.width
	word, bit := idx/64, uint(idx%64)

	return (g.bits[word] & (1 << bit)) != 0
}

// EachTree calls fn(x, y) for every active tree in the grid.
// Zero allocations, fastest possible loop.
func (g *TreeGrid) EachTree(fn func(x, y int)) {
	for wordIdx, word := range g.bits {
		// Skip 64 empty tiles in a single check
		for word != 0 {
			// Find the index of the lowest set bit (hardware instruction)
			bitIdx := bits.TrailingZeros64(word)

			// Convert flat bit index back to (x, y) coordinates
			flatIdx := wordIdx*64 + bitIdx
			x := flatIdx % g.width
			y := flatIdx / g.width

			fn(x, y)

			// Clear the lowest set bit so the next iteration finds the next tree
			word &= word - 1
		}
	}
}

// All returns a standard Go 1.23+ range-over-func iterator:
// for x, y := range grid.All() { ... }
func (g *TreeGrid) All() iter.Seq2[int, int] {
	return func(yield func(int, int) bool) {
		for wordIdx, word := range g.bits {
			for word != 0 {
				bitIdx := bits.TrailingZeros64(word)
				flatIdx := wordIdx*64 + bitIdx
				if !yield(flatIdx%g.width, flatIdx/g.width) {
					return
				}
				word &= word - 1
			}
		}
	}
}

func (g *TreeGrid) HasSquaresOfSize(size int) {

	// Identify all points that are potential top left as 'tree'
	// Current position if + offset size > width / height then it is not top left
	numSquares := 0
	for i := range size {
		for j := range size {
			// Check if
			// DEBUG
			//fmt.Println("Check at: x:", i, "y:", j)
			if g.HasTree(i, j) {
				// DEBUG
				//fmt.Println("Found at:", i, "y:", j)
				for z := 1; z < size; z++ {
					// DEBUG
					//fmt.Println("Combo:", i, "z:", z)
					// Assume it is topLeft
					// If any not match then  ignore + continue
					//if i+z > size+1 {
					//	fmt.Println("IGNORE is not bottom left")
					//	continue
					//}
					//if j+z > size+1 {
					//	fmt.Println("IGNORE is not top right")
					//	continue
					//}

					// If in here it menas top left is a 'Tree'; all other 3 points need to agree
					if g.HasTree(i, j+z) && g.HasTree(i+z, j) && g.HasTree(i+z, j+z) {
						// OK got here .. now can check the other 3 points ..
						//fmt.Println("TOPLEFT: ", i, ",", j)
						//fmt.Println("TOPRIGHT: x:", i, " y:", j+z, " ", g.HasTree(i, j+z))
						//fmt.Println("BOTTOMLEFT: x:", i+z, " y:", j, " ", g.HasTree(i+z, j))
						//fmt.Println("BOTTOMRIGHT: x:", i+z, " y:", j+z, " ", g.HasTree(i+z, j+z))
						//fmt.Println("FOUND SQUARE!!!")
						numSquares++
					}
				}
			}
		}
	}
	fmt.Println("NO SQ:", numSquares)
}

func SetupTestCaseOne() *TreeGrid {
	// We will know the width (no of cols) and height (no of rows)
	// Test case
	/*
		#.###
		.##.#
		##.##
		.#.#.
		.##.#
	*/
	//  (1,2)
	//  (1,4)
	//  (4,1)
	//  (4,4)

	tree := NewTreeGrid(5, 5)
	// Row 0
	tree.Set(0, 0, true)
	//tree.Set(0,1, false)
	tree.Set(0, 2, true)
	tree.Set(0, 3, true)
	tree.Set(0, 4, true)
	// Row 1
	//tree.Set(0, 0, true)
	tree.Set(1, 1, true)
	tree.Set(1, 2, true)
	//tree.Set(1, 3, true)
	tree.Set(1, 4, true)
	// Row 2
	tree.Set(2, 0, true)
	tree.Set(2, 1, true)
	//tree.Set(2, 2, true)
	tree.Set(2, 3, true)
	tree.Set(2, 4, true)
	// Row 3
	//tree.Set(3, 0, true)
	tree.Set(3, 1, true)
	//tree.Set(3, 2, true)
	tree.Set(3, 3, true)
	//tree.Set(3, 4, true)
	// Row 4
	//tree.Set(4, 0, true)
	tree.Set(4, 1, true)
	tree.Set(4, 2, true)
	//tree.Set(4, 3, true)
	tree.Set(4, 4, true)

	for i := range 5 {
		for j := range 5 {
			if tree.HasTree(i, j) {
				fmt.Print("#")
			} else {
				fmt.Print(".")
			}
		}
		fmt.Println()
	}
	// DEBUG
	//fmt.Println("NUM SQ:", numSquare)
	return tree
}

func FindSquaresBySize(size int, tree *TreeGrid) {
	// for i, j
	// if top left is not tree then skip ..
	tree.HasSquaresOfSize(size)
}

func CheckFindSquaresBySizeSamples() {
	// Read multiline examples as stream ..
	ex1 := `              
#.###
.##.#
##.##
.#.#.
.##.#
`
	ex2 := `
#...#
.....
.....
.....
#...#
`
	ex3 := `
.#..#
.....
.....
.#..#
.....
`
	ex4 := `
.....
.....
.##..
.##..
.....
`
	ex5 := `
#.###
.##.#
##.##
.#.#.
.##.#
`

	// 2 SQ

	ex6 := `
#..#
.##.
.##.
#..#
`
	ex7 := `
#...#
.....
..#.#
.....
#.#.#
`
	ex8 := `
#...#..
.......
..#...#
.......
#...#..
.......
..#...#
`

	ex9 := `
.##..
.##.#
.....
#.##.
..##.
`
	// 5 SQ - (four small and one large)
	ex10 := `
#.#.#
.....
#.#.#
.....
#.#.#
`

	// This map contains 30 squares:
	ex11 := `
#####
#####
#####
#####
#####
`

	for _, sample := range []string{
		ex1, ex2, ex3, ex4, ex5, ex6, ex7,
		ex8, ex9, ex10, ex11,
	} {
		numRow := 0
		numCol := 0
		maxRow := strings.Count(sample, "\n")
		fmt.Println("MAX ROW: ", maxRow)
		// if over allocated is ok??
		tree := NewTreeGrid(maxRow, maxRow)

		multi := strings.NewReader(sample)
		s := bufio.NewScanner(multi)
		for s.Scan() {
			line := strings.TrimSpace(s.Text())
			if len(line) == 0 {
				fmt.Println("EMPTY LINE: Skip ..")
				continue
			}
			fmt.Println(line)
			if numCol == 0 {
				numCol = len(strings.Split(line, ""))
			}
			// now add the data ...
			for i, v := range strings.Split(line, "") {
				exist := false
				if strings.Contains(v, "#") {
					exist = true
				}
				tree.Set(numRow, i, exist)
			}
			numRow++
		}
		// For completeness will show how many column + row; flag if not a SQ?
		fmt.Println("COL: ", numCol, " ROW: ", numRow)
		// DEBUG
		//fmt.Println(tree)
		tree.HasSquaresOfSize(numCol)
		// Now analyze ..
		fmt.Println("========================*****************************============")
	}

}

func Part1() {

	numRow := 0
	numCol := 0

	// Now read sample input of the real thing ..10x10?
	// so even if not fully square will ignore when readin gin the data?
	f, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
		return
	}
	defer f.Close()

	// Inefficeint but get it working first!!
	// Better wsy if via fixed buffer - https://hyr.mn/counting-flowers-on-the-wall
	readBytes, rerr := io.ReadAll(f)
	if rerr != nil {
		log.Fatal(rerr)
		return
	}
	maxRow := strings.Count(string(readBytes), "\n")
	fmt.Println("MAX ROW: ", maxRow)
	// if over allocated is ok??
	tree := NewTreeGrid(maxRow, maxRow)

	// Reset so can read adgain
	if _, skerr := f.Seek(0, io.SeekStart); skerr != nil {
		log.Fatal(skerr)
		return
	}
	s := bufio.NewScanner(f)
	for s.Scan() {
		line := strings.TrimSpace(s.Text())
		if len(line) == 0 {
			fmt.Println("EMPTY LINE: Skip ..")
			continue
		}
		fmt.Println(line)
		if numCol == 0 {
			numCol = len(strings.Split(line, ""))
		}
		// now add the data ...
		for i, v := range strings.Split(line, "") {
			exist := false
			if strings.Contains(v, "#") {
				exist = true
			}
			tree.Set(numRow, i, exist)
		}
		numRow++
	}
	// For completeness will show how many column + row; flag if not a SQ?
	fmt.Println("COL: ", numCol, " ROW: ", numRow)
	// DEBUG
	//fmt.Println(tree)
	tree.HasSquaresOfSize(numCol)
	// Now analyze ..
	fmt.Println("========================*****************************============")

}
func main() {
	fmt.Println("Day 03!!")
	//SetupTestCaseOne()

	// Hardcoded ..
	//tree := SetupTestCaseOne()
	//FindSquaresBySize(5, tree)

	//CheckFindSquaresBySizeSamples()
	Part1()
}
