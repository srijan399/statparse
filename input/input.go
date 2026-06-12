package input

import (
	"concurrentChecker/types"
	"fmt"
)

func InputURLs() types.URLChecker {
	urlList := types.URLChecker{}
	for range 3 {
		// Getting URL
		var urlInfo string
		fmt.Println("Enter a URL:")
		fmt.Scan(&urlInfo)

		urlList.Urls = append(urlList.Urls, types.URL{
			Value: urlInfo,
			IsUp:  false,
		})
		fmt.Printf("URL is: %v\n", urlInfo)
	}
	return urlList
}
