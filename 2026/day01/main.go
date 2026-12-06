package main

import (
	"bufio"
	"cmp"
	"fmt"
	"os"
	"slices"
	"strconv"

	"github.com/sourcegraph/conc/stream"
)

type keyCount struct {
	KeyID string
	Count int
}

func SummarizeRun(counts map[string]int) {
	// DEBUG
	//fmt.Println(counts) // Output: map[101:2 202:1]

	// 1. Move map entries into a slice
	entries := make([]keyCount, 0, len(counts))
	for k, v := range counts {
		entries = append(entries, keyCount{KeyID: k, Count: v})
	}

	// 2. Sort descending by Count (tie-break ascending by KeyID)
	slices.SortFunc(entries, func(a, b keyCount) int {
		if n := cmp.Compare(b.Count, a.Count); n != 0 {
			return n
		}
		return cmp.Compare(a.KeyID, b.KeyID)
	})

	// DEBUG
	// fmt.Println(entries)

	// 3. Safely take the top 3 (handles maps with fewer than 3 keys)
	top3 := entries[:min(3, len(entries))]
	total := 1 // get the total multiply ..
	for _, item := range top3 {
		fmt.Printf("KeyID: %s | Count: %d\n", item.KeyID, item.Count)
		parseInt, err := strconv.ParseInt(item.KeyID, 10, 64)
		if err != nil {
			panic(err)
		}
		total *= int(parseInt)
	}

	// Final result in terms of int
	fmt.Println("TOTAL:", total)
}

func HardcodedData() {
	items := []string{"1", "4", "2", "2", "3"}

	counts := make(map[string]int)

	s := stream.New().WithMaxGoroutines(10)

	for _, item := range items {
		item := item
		s.Go(func() stream.Callback {
			// 1. Runs concurrently across worker goroutines
			// keyID := item

			// 2. Callback runs sequentially on a single goroutine (map-safe!)
			return func() {
				counts[item]++
			}
		})
	}

	s.Wait()
	SummarizeRun(counts)
}

func StreamingData(fileName string) {
	counts := make(map[string]int)
	s := stream.New().WithMaxGoroutines(10)

	// Stream files into callback ..
	f, err := os.Open(fileName)
	if err != nil {
		panic(err)
	}

	scanner := bufio.NewScanner(f)

	for scanner.Scan() {
		item := scanner.Text()
		s.Go(func() stream.Callback {
			// 2. Callback runs sequentially on a single goroutine (map-safe!)
			return func() {
				counts[item]++
			}
		})
	}

	s.Wait()
	SummarizeRun(counts)
}

func Part1() {
	//HardcodedData()
	// DEBUG
	//StreamingData("test.txt")
	// REAL
	StreamingData("input.txt")
}

func Part2(fileName string) {
	counts := make(map[string]int)
	s := stream.New().WithMaxGoroutines(10)

	// Stream files into callback ..
	f, err := os.Open(fileName)
	if err != nil {
		panic(err)
	}

	scanner := bufio.NewScanner(f)

	for scanner.Scan() {
		item := scanner.Text()
		s.Go(func() stream.Callback {
			// 2. Callback runs sequentially on a single goroutine (map-safe!)
			return func() {
				counts[item]++
			}
		})
	}

	s.Wait()
	// DEBUG
	fmt.Println(counts) // Output: map[101:2 202:1]

	// 1. Move map entries into a slice
	entries := make([]keyCount, 0, len(counts))
	for k, v := range counts {
		entries = append(entries, keyCount{KeyID: k, Count: v})
	}

	// 2. Sort ascending by Count (tie-break ascending by KeyID)
	slices.SortFunc(entries, func(a, b keyCount) int {
		if n := cmp.Compare(a.Count, b.Count); n != 0 {
			return n
		}
		return cmp.Compare(a.KeyID, b.KeyID)
	})

	// DEBUG
	// fmt.Println(entries)

	// 3. Safely take the top 3 (handles maps with fewer than 3 keys)
	bottom3 := entries[:min(3, len(entries))]
	// 3. Safely take the bottom 3 (handles maps with fewer than 3 keys)
	//bottom3 := entries[max(0, len(entries)-3):]
	total := 1 // get the total multiply ..
	for _, item := range bottom3 {
		fmt.Printf("KeyID: %s | Count: %d\n", item.KeyID, item.Count)
		parseInt, err := strconv.ParseInt(item.KeyID, 10, 64)
		if err != nil {
			panic(err)
		}
		total *= int(parseInt)
	}

	// Final result in terms of int
	fmt.Println("TOTAL:", total)
}

func main() {
	fmt.Println("Day01 of AOD!!")
	//Part1()
	//Part2("test.txt")
	Part2("input.txt")
}
