// Hindustan Times Article API – Go example
// Usage: PILOTERR_API_KEY=your-key go run article.go
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"time"
)

func main() {
	params := url.Values{}
	params.Set("query", "https://tech.hindustantimes.com/ht-verified/home-appliances/xiaomi-mijia-smart-air-purifier-6-review-i-tested-its-performance-during-peak-pollution-days-ht-verified-71796034518886.html")

	req, _ := http.NewRequest("GET", "https://api.piloterr.com/v2/hindustantimes/article?"+params.Encode(), nil)
	req.Header.Set("x-api-key", os.Getenv("PILOTERR_API_KEY"))

	client := &http.Client{Timeout: 120 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		fmt.Fprintf(os.Stderr, "Piloterr error %d: %s\n", resp.StatusCode, body)
		os.Exit(1)
	}

	var pretty bytes.Buffer
	json.Indent(&pretty, body, "", "  ")
	fmt.Println(pretty.String())
}
