package main

import (

"fmt"
"cmp"
"slices"
"github.com/sourcegraph/conc/stream"
)

type keyCount struct {
	KeyID string
	Count int
}

func main() {
	fmt.Println("Day01 of AOD!!")
items := []string{"item1", "item4", "item2", "item2", "item3"}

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

	fmt.Println(counts) // Output: map[101:2 202:1]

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

	for _, item := range top3 {
		fmt.Printf("KeyID: %s | Count: %d\n", item.KeyID, item.Count)
	}
}
