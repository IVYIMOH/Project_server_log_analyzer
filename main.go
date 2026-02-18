package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

/*
Example log format expected:

127.0.0.1 - - [19/Feb/2026:10:15:32] "GET /index.html HTTP/1.1" 200 512
*/

type LogEntry struct {
	IP        string
	Timestamp string
	Method    string
	Path      string
	Status    int
	Size      int
}

// parseLine converts one raw log line into a structured LogEntry
func parseLine(line string) (LogEntry, error) {
	var entry LogEntry

	parts := strings.Split(line, " ")
	if len(parts) < 10 {
		return entry, fmt.Errorf("invalid log line: %s", line)
	}

	entry.IP = parts[0]
	entry.Timestamp = strings.Trim(parts[3], "[")
	entry.Method = strings.Trim(parts[5], "\"")
	entry.Path = parts[6]

	status, err := strconv.Atoi(parts[8])
	if err != nil {
		return entry, fmt.Errorf("invalid status code")
	}
	entry.Status = status

	size, err := strconv.Atoi(parts[9])
	if err != nil {
		return entry, fmt.Errorf("invalid size")
	}
	entry.Size = size

	return entry, nil
}

// Stats holds aggregated results
type Stats struct {
	StatusCount map[int]int
	PathCount   map[string]int
}

// constructor
func newStats() *Stats {
	return &Stats{
		StatusCount: make(map[int]int),
		PathCount:   make(map[string]int),
	}
}

// add a parsed entry into stats
func (s *Stats) add(entry LogEntry) {
	s.StatusCount[entry.Status]++
	s.PathCount[entry.Path]++
}

// processFile reads and analyzes the log file
func processFile(path string) (*Stats, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	stats := newStats()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()

		entry, err := parseLine(line)
		if err != nil {
			// skip bad lines but keep going
			continue
		}

		stats.add(entry)
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return stats, nil
}

// printStats outputs the results
func printStats(stats *Stats) {
	fmt.Println("====== STATUS CODES ======")
	for code, count := range stats.StatusCount {
		fmt.Printf("%d -> %d\n", code, count)
	}

	fmt.Println("\n====== PATH HITS ======")
	for path, count := range stats.PathCount {
		fmt.Printf("%s -> %d\n", path, count)
	}
}

func main() {
	// Expect file path as CLI argument
	if len(os.Args) < 2 {
		log.Fatal("Usage: go run main.go <path-to-log-file>")
	}

	logFilePath := os.Args[1]

	stats, err := processFile(logFilePath)
	if err != nil {
		log.Fatal(err)
	}

	printStats(stats)
}
