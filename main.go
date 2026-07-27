package main

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"sync"
)

func main() {
	switch {
	case len(os.Args) < 4:
		fmt.Println("not enough arguments provided")
		os.Exit(1)
	case len(os.Args) > 4:
		fmt.Println("too many arguments provided")
		os.Exit(1)
	}
	rawBaseURL := os.Args[1]
	maxConcurrency, err := strconv.Atoi(os.Args[2])
	if err != nil {
		fmt.Printf("error with provided maximum concurrency value: %v\n", err)
		os.Exit(1)
	}
	maxPages, err := strconv.Atoi(os.Args[3])
	if err != nil {
		fmt.Printf("error with provided maximum pages value: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("starting crawl of: %s\n", rawBaseURL)

	pages := make(map[string]PageData)
	parsedBaseURL, err := url.Parse(rawBaseURL)
	if err != nil {
		fmt.Printf("error parsing URL '%s': %v\n", rawBaseURL, err)
	}

	ch := make(chan struct{}, maxConcurrency)

	cfg := config{
		pages:              pages,
		baseURL:            parsedBaseURL,
		mu:                 &sync.Mutex{},
		concurrencyControl: ch,
		wg:                 &sync.WaitGroup{},
		maxPages:           maxPages,
	}

	cfg.wg.Add(1)
	go cfg.crawlPage(rawBaseURL)
	cfg.wg.Wait()

	if err := writeJSONReport(cfg.pages, "report.json"); err != nil {
		fmt.Printf("error writing JSON report: %v\n", err)
	}
}
