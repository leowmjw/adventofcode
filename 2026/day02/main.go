package main

import (
	"bufio"
	"fmt"
	"iter"
	"os"
	"slices"
	"sort"
	"strings"
)

func HardCodedPattern() {
	// curretnPattern is repesting but it is for a small program ..
	//program := "obbvb"
	program := "roygbv"
	//program := "vbgyor"
	//program := "vvvvvv"
	currentPattern := "roygbvroygbvroygbvroygbvroygbvroygbvroygbvroygbv"
	currentPointer := 0

	for _, v := range program {
		fmt.Println("ASCII:", v)
		fmt.Println("CURRENT PATTERN:", currentPattern)
		loopCount := 0
		for i := range currentPattern {
			fmt.Println("POS: ", i, " CODE: ", currentPattern[i], "LOOP: ", loopCount)
			// If current position is already the pattern; we need to move on ..
			if loopCount > 0 && int(currentPattern[i]) == int(v) {
				fmt.Println("MATCHED!!!")
				currentPattern = currentPattern[i:]
				break
			}
			fmt.Println("CONTINUE ...")
			loopCount++
		}
		currentPointer += loopCount
		fmt.Println("RUNNING COUNT: ", currentPointer)
	}

	fmt.Println("CURRENT POINTER:", currentPointer)

}

func HardCodedProgramDynPattern(program string) {
	// Patterns repeat forever until .. program all macthes ..
	// The waypoints appear in a repeating pattern of six colors:
	//		red (r), orange (o), yellow (y), green (g), blue (b), and violet (v).
	// The robot starts at a red waypoint.
	pattern := "roygbv"
	currentPointer := 0

	// Anonymous iterator function
	repeatForever := iter.Seq[byte](func(yield func(byte) bool) {
		for i := 0; ; i++ {
			if !yield(pattern[i%len(pattern)]) {
				return // Stops cleanly when the caller breaks out of the loop
			}
		}
	})

	for _, v := range program {
		// DEBUG
		fmt.Println("ASCII:", v)
		//fmt.Println("CURRENT PATTERN:", currentPattern)
		loopCount := 0
		for ch := range repeatForever {
			// DEBUG
			//fmt.Printf("%c ", ch)
			fmt.Println(" CODE: ", ch, "LOOP: ", loopCount)
			// If current position is already the pattern; we need to move on ..
			if loopCount > 0 && int(ch) == int(v) {
				// Below DEBUG fixed; comment out above
				//if loopCount > 2 {
				fmt.Println("MATCHED!!!")
				break
			}
			fmt.Println("CONTINUE ...")
			loopCount++
		}
		currentPointer += loopCount
		// DEBUG
		fmt.Println("RUNNING COUNT: ", currentPointer)
	}
	fmt.Println("FINAL DISTANCE", currentPointer)
}

func HardCodedProgramStatefulPattern(program string) {
	// Patterns repeat forever until .. program all macthes ..
	// The waypoints appear in a repeating pattern of six colors:
	//		red (r), orange (o), yellow (y), green (g), blue (b), and violet (v).
	// The robot starts at a red waypoint.
	pattern := "roygbv"
	currentPointer := 0

	// Anonymous iterator function
	repeatForever := iter.Seq[byte](func(yield func(byte) bool) {
		for i := 0; ; i++ {
			if !yield(pattern[i%len(pattern)]) {
				return // Stops cleanly when the caller breaks out of the loop
			}
		}
	})

	// Convert push-iterator into a stateful pull-iterator
	next, stop := iter.Pull(repeatForever)
	defer stop() // Clean up resources when completely done
	// Get the first char in the sequence
	ch, _ := next()

	for _, v := range program {
		//fmt.Println("CURRENT PATTERN:", currentPattern)
		loopCount := 0
		for {
			// Once there is a match or the first run; not need to pull next; remember previous
			if loopCount > 0 {
				ch, _ = next()
			}
			// DEBUG
			//fmt.Printf("%c ", ch)
			//fmt.Println(" CODE: ", ch, "LOOP: ", loopCount)
			// If current position is already the pattern; we need to move on ..
			if loopCount > 0 && int(ch) == int(v) {
				// Below DEBUG fixed; comment out above
				//if loopCount > 2 {
				//fmt.Println("MATCHED!!!")
				break
			}
			//fmt.Println("CONTINUE ...")
			loopCount++
		}
		currentPointer += loopCount
		// DEBUG
		//fmt.Println("RUNNING COUNT: ", currentPointer)
	}
	fmt.Println("FINAL DISTANCE", currentPointer)
}

func StreamingProgramStatefulPattern(fileName string) {

	// Stream files into callback ..
	f, err := os.Open(fileName)
	if err != nil {
		panic(err)
	}
	scanner := bufio.NewScanner(f)

	for scanner.Scan() {
		//fmt.Println("CHAR: ", scanner.Bytes())
		//if scanner.Err() != nil {
		//	panic(scanner.Err())
		//}
		HardCodedProgramStatefulPattern(scanner.Text())
	}
}

func Part1() {
	//HardCodedPattern()
	//HardCodedProgramDynPattern("obbvb")
	//HardCodedProgramStatefulPattern("obbvb")
	// Full test ..
	//for _, v := range []string{"obbvb", "roygbv", "vbgyor", "vvvvvv"} {
	//	HardCodedProgramStatefulPattern(v)
	//}
	// partial data
	//StreamingProgramStatefulPattern("test.txt")
	// Full data
	StreamingProgramStatefulPattern("input.txt")
}

func reOrderProgram(initialProgram string) string {
	// for each type in this order; repeat as many in reverse order
	// reversedPattern = "r","v","b","g","y","o"

	// DEBUG
	//fmt.Println("ORIGINAL: ", initialProgram)

	// Test cases:
	// So, the program rybryb could be rearranged into rrbbyy, giving a total distance of 32.
	// The program vrvbvg could be rearranged into rvvvbg, a total distance of 33.
	// The program groovyyoyo could be rearranged for a total distance of 55.
	// The program roygbvroygbvroygbv could be rearranged for a total distance of 103.
	// Count each type and just redo the same number; and combine it back togetehr ..
	c := strings.Split(initialProgram, "")
	sort.Strings(c)

	// DEBUG
	//fmt.Println("GROUPED: ", c)

	reOrderedProgram := make([][]string, len(c))
	for _, v := range c {
		switch v {
		case "r":
			reOrderedProgram[0] = append(reOrderedProgram[0], "r")
		case "v":
			reOrderedProgram[1] = append(reOrderedProgram[1], "v")
		case "b":
			reOrderedProgram[2] = append(reOrderedProgram[2], "b")
		case "g":
			reOrderedProgram[3] = append(reOrderedProgram[3], "g")
		case "y":
			reOrderedProgram[4] = append(reOrderedProgram[4], "y")
		case "o":
			reOrderedProgram[5] = append(reOrderedProgram[5], "o")
		default:
			panic(v)
		}
	}
	// DEBUG
	//fmt.Println("REORDERED: ", newProgram)
	return strings.Join(slices.Concat(reOrderedProgram...), "")
}

func TransformProgramStatefulPattern(fileName string) {

	// Stream files into callback ..
	f, err := os.Open(fileName)
	if err != nil {
		panic(err)
	}
	scanner := bufio.NewScanner(f)

	for scanner.Scan() {
		initialProgram := scanner.Text()
		program := reOrderProgram(initialProgram)
		// DEBUG
		fmt.Println("NEW: ", program)
		HardCodedProgramStatefulPattern(program)
	}
}

func Part2() {
	// Single test case
	//program := reOrderProgram("rybryb")
	// DEBUG
	//fmt.Println(program)
	//HardCodedProgramStatefulPattern(program)

	// Test samples
	//for _, v := range []string{"rybryb", "vrvbvg", "groovyyoyo", "roygbvroygbvroygbv"} {
	//	program := reOrderProgram(v)
	//	// DEBUG
	//	//fmt.Println("NEW: ", program)
	//	HardCodedProgramStatefulPattern(program)
	//}

	// Test smaller input
	//TransformProgramStatefulPattern("test.txt")
	// Final input
	TransformProgramStatefulPattern("input.txt")

}
func main() {
	fmt.Println("Day02!!")
	//Part1()
	Part2()
}
