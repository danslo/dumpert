package main

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"

	"golang.org/x/net/html"
)

func fetchAndDownloadVideo(url, filename string) error {
	// Make the HTTP request
	client := &http.Client{}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return err
	}

	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	// Parse HTML and find the meta tag with property="og:video"
	doc, err := html.Parse(resp.Body)
	if err != nil {
		return err
	}

	var videoURL string
	var findMeta func(*html.Node)
	findMeta = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "meta" {
			for _, attr := range n.Attr {
				if attr.Key == "property" && attr.Val == "og:video" {
					for _, attr := range n.Attr {
						if attr.Key == "content" {
							videoURL = attr.Val
							return
						}
					}
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			findMeta(c)
		}
	}
	findMeta(doc)

	if videoURL == "" {
		return errors.New("og:video meta tag not found")
	}

	// Use ffmpeg to convert the video to mp4
	cmd := exec.Command("ffmpeg", "-i", videoURL, "-c:v", "libx264", filename)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	return cmd.Run()
}

func main() {
	if len(os.Args) < 3 {
		fmt.Println("Usage: go run main.go <url> <filename>")
		return
	}

	url := os.Args[1]
	filename := os.Args[2]

	if err := fetchAndDownloadVideo(url, filename); err != nil {
		fmt.Printf("Error: %v\n", err)
	}
}
