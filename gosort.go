// Ilkin Shirvanov 251adb133
// Resources used: ChatGPT - https://chatgpt.com/share/6b19b034-01e0-83ed-8541-a4404366e974

package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"
)

const (
	StudentName    = "Ilkin"
	StudentSurname = "Shirvanov"
	StudentID      = "251adb133"
)

// AI (ChatGPT): prompt "How should ChunkCount calculate ceil(sqrt(n)), with a minimum of 4?"
func ChunkCount(n int) int {
	count := int(math.Ceil(math.Sqrt(float64(n))))
	if count < 4 {
		return 4
	}
	return count
}

// AI (ChatGPT): prompt "How do I split a slice into k balanced chunks in Go?"
func SplitChunks(nums []int, k int) [][]int {
	if k <= 0 {
		return nil
	}

	chunks := make([][]int, k)
	baseSize := len(nums) / k
	extra := len(nums) % k
	start := 0

	for i := 0; i < k; i++ {
		size := baseSize
		if i < extra {
			size++
		}
		end := start + size
		chunks[i] = append([]int{}, nums[start:end]...)
		start = end
	}
	return chunks
}

// AI (ChatGPT): prompt "How do I merge two sorted slices using two indexes?"
func MergeTwo(a, b []int) []int {
	result := make([]int, 0, len(a)+len(b))
	i, j := 0, 0

	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
			result = append(result, a[i])
			i++
		} else {
			result = append(result, b[j])
			j++
		}
	}

	result = append(result, a[i:]...)
	result = append(result, b[j:]...)
	return result
}

// AI (ChatGPT): prompt "How can I merge multiple sorted chunks using MergeTwo?"
func MergeAll(chunks [][]int) []int {
	result := []int{}
	for _, chunk := range chunks {
		result = MergeTwo(result, chunk)
	}
	return result
}

// AI (ChatGPT): prompt "How do I wait for several goroutines using sync.WaitGroup?"
func SortChunks(chunks [][]int, sortFn func([]int)) {
	var wg sync.WaitGroup

	for _, chunk := range chunks {
		wg.Add(1)
		go func(c []int) {
			defer wg.Done()
			sortFn(c)
		}(chunk)
	}

	wg.Wait()
}

// AI (ChatGPT): prompt "How do I copy a slice before sorting chunks concurrently and merging them?"
func ConcurrentSort(nums []int) []int {
	copied := append([]int{}, nums...)
	chunks := SplitChunks(copied, ChunkCount(len(copied)))
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

// AI (ChatGPT): prompt "How do I parse integers line by line and report the first invalid line?"
func ParseNumbers(text string) ([]int, error) {
	lines := strings.Split(text, "\n")
	numbers := []int{}

	for i, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		number, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid integer %q", i+1, line)
		}

		numbers = append(numbers, number)
	}

	return numbers, nil
}
