package main

import (
	"fmt"
	"net/url"
	"os"
	"sync"
)

func main() {
	switch {
	case len(os.Args) < 2:
		fmt.Println("no website provided")
		os.Exit(1)
	case len(os.Args) > 2:
		fmt.Println("too many arguments provided")
		os.Exit(1)
	}
	rawBaseURL := os.Args[1]
	fmt.Printf("starting crawl of: %s\n", rawBaseURL)

	pages := make(map[string]PageData)
	parsedBaseURL, err := url.Parse(rawBaseURL)
	if err != nil {
		fmt.Printf("error parsing URL '%s': %v\n", rawBaseURL, err)
	}

	ch := make(chan struct{}, 10)

	cfg := config{
		pages:              pages,
		baseURL:            parsedBaseURL,
		mu:                 &sync.Mutex{},
		concurrencyControl: ch,
		wg:                 &sync.WaitGroup{},
	}

	cfg.wg.Add(1)
	go cfg.crawlPage(rawBaseURL)
	cfg.wg.Wait()

	for normalizedURL, page := range pages {
		fmt.Printf("%+v\n - %s\n", page, normalizedURL)
	}
}
