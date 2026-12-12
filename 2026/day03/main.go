package main

import (
	"fmt"
	"iter"
	"math/bits"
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
		g.bits[word] |= (1 << bit)
	} else {
		g.bits[word] &^= (1 << bit)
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
	// Current position if + offset size > width / height then it is not top left
	for i := range g.height {
		for j := range g.width {
			if g.HasTree(i, j) {
				// Assume it is topLeft
				// If any not match then  ignore + continue
				if i+size > g.height {
					fmt.Println("IGNORE is not top left")
					continue
				}
				if j+size > g.width {
					fmt.Println("IGNORE is not top right")
					continue
				}
				// OK got here .. now can check the other 3 points ..
				fmt.Println("TOPLEFT: ", i, ",", j)
				fmt.Println("TOPRIGHT: ", g.HasTree(i, j+size))
				fmt.Println("BOTTOMLEFT: ", g.HasTree(i+size, j))
				fmt.Println("BOTTOMRIGHT: ", g.HasTree(i+size, j+size))
			}
		}
	}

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
	//noRow := 5
	//noCol := 5
	//fmt.Println("ROWS: ", noRow, " COLS: ", noCol)
	//// Always same; real data is n = 141 ..
	//sparseGrid := make([]string, noRow)
	////for i := range sparseGrid {
	////	// read the next row
	////	// burst it into chars ...
	////	// if has the # ASCII; just put the index with a ','
	////	sparseGrid[i] = make([]int, noCol)
	////
	////}
	//// Row will have list of column with trees
	//sparseGrid[0] = "#0 #2 #3 #4"
	//sparseGrid[1] = "#1 #2 #4"
	//sparseGrid[2] = "#0 #1 #3 #4"
	//sparseGrid[3] = "#1 #3"
	//sparseGrid[4] = "#1 #2 #4"
	//
	//// Expand from 2x2 till noCol; all matched concurrently ..
	//// GRID (ALL MUST MATCH!!):
	//// Start indexRow, Start indexCol
	//// Start indexRow, Start indexCol + currentOffset
	//// Start indexRow + currentOffset, Start indexCol
	//// Start indexRow + currentOffset, Start indexCol + currentOffset
	//// Just use string contains with pattern? #0 #11 #40
	//numSquare := 0
	//for offset := 1; offset <= noRow; offset++ {
	//	for i := range noRow {
	//		// Logic if topLeft, topRight, bottomLeft, bottomRight MATCH
	//		// PRINT COMBO: numSquare++
	//		topLeft := i
	//		topRight := i + offset
	//		bottomLeft := i
	//		bottomRight := i + 1 + offset
	//		strings.Contains(sparseGrid[i], "")
	//	}
	//}
	//
	//fmt.Println("NUM SQ:", numSquare)
	return tree
}

func FindSquaresBySize(size int) {
	// for i, j
	// if top left is not tree then skip ..
	tree := SetupTestCaseOne()
	tree.HasSquaresOfSize(size)
}

func main() {
	fmt.Println("Day 03!!")
	//SetupTestCaseOne()
	FindSquaresBySize(3)
}
