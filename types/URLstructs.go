package types

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"sync"
	"time"
)

type URL struct {
	Value    string
	IsUp     bool
	Response *http.Response
	Error    error
}

type URLChecker struct {
	Urls []URL
}

func (urlList *URLChecker) NormalRoutine() {
	var total_time int64

	fmt.Printf("\n================\nNormal Exec\n================\n")
	for i := range urlList.Urls {
		current_url := &urlList.Urls[i]
		total_time += current_url.CheckStatus()
	}

	fmt.Printf("\nTotal time to fetch 3 URLs without goroutines: %vms\n", total_time)
}

func check(url *URL, wg *sync.WaitGroup) {
	defer wg.Done()
	url.CheckStatus()
}

func (urlList *URLChecker) ThreadedRoutine() {
	fmt.Printf("\n================\nConcurrent Exec\n================\n")
	start := time.Now()

	var wg sync.WaitGroup

	for i := range urlList.Urls {
		wg.Add(1)
		go check(&urlList.Urls[i], &wg)
	}

	wg.Wait()

	elapsed := time.Since(start)

	fmt.Printf(
		"\nConcurrent execution completed in %vms\n",
		elapsed.Milliseconds(),
	)
}

func (singleURL *URL) CheckStatus() int64 {
	start := time.Now()
	res, err := http.Get(singleURL.Value)
	elapsed := time.Since(start)

	singleURL.Response = res
	singleURL.Error = err

	if err != nil {
		fmt.Printf("\nError getting URL %v | Error: %v\n", singleURL.Value, singleURL.Error)
		return elapsed.Microseconds()
	}

	if res.StatusCode >= 200 && res.StatusCode < 400 {
		singleURL.IsUp = true
		defer res.Body.Close()
		responseBody, err := io.ReadAll(singleURL.Response.Body)
		if err != nil {
			fmt.Println("Error reading response body.")
		}

		u, err := url.Parse(singleURL.Value)
		if err != nil {
			log.Fatal(err)
		}

		fileName := fmt.Sprintf("%v.log", u.Hostname())
		f, err := os.OpenFile(fileName, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)

		if _, err := f.WriteString(string(responseBody)); err != nil {
			f.Close()
			log.Fatal(err)
		}

		if err := f.Close(); err != nil {
			log.Fatal(err)
		}

	}

	fmt.Printf("\nURL: %v\nUp Right now? %v\nTime to fetch: %v\n", singleURL.Value, singleURL.IsUp, elapsed.Milliseconds())

	return elapsed.Milliseconds()
}
