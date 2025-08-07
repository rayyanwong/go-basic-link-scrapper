package main

import (
	"fmt"
	"log"
	"net/http"
	"strings"

	"golang.org/x/net/html"
)

func getHeaders(link string) bool {
	resp, err := http.Head(link)
	if err != nil {

		log.Printf("HEAD request failed for %s: %v\n", link, err)
		return false
	}
	defer resp.Body.Close() // Important to close the response body even for HEAD request
	// log.Println("status: ", resp.StatusCode)
	return resp.StatusCode == 200
}

func extractLinks(n *html.Node, links *[]string, visited map[string]bool) {
	if n.Type == html.ElementNode && n.Data == "a" {
		// log.Println("Found link")
		for _, val := range n.Attr {
			if val.Key == "href" {
				foo := strings.Split(val.Val, "/")[1:]
				if len(foo) == 1 && foo[0] != val.Val && !visited[foo[0]] {
					visited[foo[0]] = true
					// log.Println("Found link: ", val.Val)
					// log.Println("Current links: ", links)
					// then scrape inside this link
					nextLink := fmt.Sprintf("%s%s", "https://scrape-me.dreamsofcode.io", val.Val)
					if getHeaders(nextLink) {
						// log.Println("Next link: ", nextLink)
						*links = append(*links, foo[0])
						nextScrapeLinks := mainHelper(nextLink, visited)
						*links = append(*links, nextScrapeLinks...)
						// log.Println("Next scrape: ", nextScrapeLinks)
					} else {
						log.Println("Skipping deadlink of: ", nextLink)
					}
				}
			}
		}
	}

	for c := n.FirstChild; c != nil; c = c.NextSibling {
		extractLinks(c, links, visited)
	}
}

func mainHelper(link string, visited map[string]bool) []string {
	var links []string
	if visited[link] {
		return []string{}
	}
	visited[link] = true
	ok := getHeaders(link) // checks if we get correct status;
	if !ok {
		log.Println("Not ok response xd")
		return []string{}
	}
	response, err := http.Get(link) // get the body from here
	if err != nil {
		log.Fatal("Error during GET request")
	}
	defer response.Body.Close()

	doc, err := html.Parse(response.Body)
	if err != nil {
		log.Println("Error occured while Parsing html: ", err)
	}

	extractLinks(doc, &links, visited)
	return links
}

func main() {
	log.Println("Starting...")
	visited := make(map[string]bool)
	link := "https://scrape-me.dreamsofcode.io"
	final := mainHelper(link, visited)

	log.Printf("Links extracted: [%s]", strings.Join(final, ", /"))
}
