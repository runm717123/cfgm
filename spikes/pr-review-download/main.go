package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

func refreshPreviewFixture() error {
	client := &http.Client{Timeout: 5 * time.Second}
	response, err := client.Get("https://example.com/")
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("fetch preview fixture: %s", response.Status)
	}

	file, err := os.CreateTemp("", "cfgm-preview-*.html")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	defer file.Close()

	_, err = io.Copy(file, io.LimitReader(response.Body, 64<<10))
	return err
}

func main() {
	if err := refreshPreviewFixture(); err != nil {
		log.Fatal(err)
	}
}
