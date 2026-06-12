package main

import (
	"concurrentChecker/input"
	"concurrentChecker/types"
	"fmt"
)

func main() {
	urlList := types.URLChecker{}
	fmt.Println("Concurrent URL Checker: Goroutines + Channels + Waitgroups")

	urlList = input.InputURLs()
	urlList.NormalRoutine()

	urlList.ThreadedRoutine()
}
