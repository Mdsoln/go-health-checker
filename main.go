package main

import (
	"fmt"
	"net/http"
	"time"
)

func checkUrl(url string, ch chan string) {
	client := http.Client{
		Timeout: 5 * time.Second,
	}

	resp, err := client.Get(url)
	if err != nil {
		ch <- fmt.Sprintf("[DOWN] %s (Error: %v)", url, err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK {
		ch <- fmt.Sprintf("[UP] %s (Status: %d)", url, resp.StatusCode)
	} else {
		ch <- fmt.Sprintf("[DOWN] %s (Status: %d)", url, resp.StatusCode)
	}

}

func main() {

	urls := []string{
		"https://golang.org",
		"https://google.com",
		"https://github.com",
		"https://this-is-a-fake-domain-12345.com",
	}

	resultChannel := make(chan string)
	fmt.Println("Starting concurrent health check...")
	startTime := time.Now()

	for _, url := range urls {
		go checkUrl(url, resultChannel)
	}

	for i := 0; i < len(urls); i++ {
		fmt.Println(<-resultChannel)
	}

	fmt.Printf("\nAll checks completed in: %v\n", time.Since(startTime))
}
