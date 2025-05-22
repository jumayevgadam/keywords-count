package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"sync"
)

type KeywordCounter struct {
	counts map[string]int
	mu     sync.Mutex
}

const two = 2

// addCount adds the count of a keyword to the map.
func (kw *KeywordCounter) addCount(keyword string, count int) {
	kw.mu.Lock()
	defer kw.mu.Unlock()
	kw.counts[keyword] += count
	kw.counts["total"] += count
}

// getCount returns the count of a keyword from the map.
func (kw *KeywordCounter) getCount(keyword string) int {
	kw.mu.Lock()
	defer kw.mu.Unlock()

	return kw.counts[keyword]
}

// readLines reads a file and returns its lines as a slice of strings.
func readLines(filePath string) ([]string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %v", err.Error())
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	return lines, scanner.Err()
}

// countKeywordsInLines counts the occurrences of keywords in the given lines.
func countKeywordsInLines(lines []string, keywords []string, kw *KeywordCounter, wg *sync.WaitGroup) {
	defer wg.Done()

	for _, line := range lines {
		line = strings.ToLower(line)

		for _, keyword := range keywords {
			if strings.Contains(line, keyword) {
				kw.addCount(keyword, 1)
			}
		}
	}
}

func main() {
	if len(os.Args) < two {
		fmt.Fprintln(os.Stdout, "Usage: go run main.go <filepath>")
		return
	}

	filePath := os.Args[1]
	keywords := []string{"success", "goal", "part", "difficult", "aa"}

	lines, err := readLines(filePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error reading file: %v\n", err.Error())
		return
	}

	counter := &KeywordCounter{
		counts: make(map[string]int),
	}

	mid := len(lines) / two
	var wg sync.WaitGroup
	wg.Add(two)

	go countKeywordsInLines(lines[:mid], keywords, counter, &wg)
	go countKeywordsInLines(lines[mid:], keywords, counter, &wg)
	wg.Wait()
	// Print the counts for each keyword.
	for _, keyword := range keywords {
		fmt.Fprintf(os.Stdout, "%s: %d\n", keyword, counter.getCount(keyword))
	}
	// Print the total count.
	fmt.Fprintf(os.Stdout, "total: %d\n", counter.getCount("total"))
}
