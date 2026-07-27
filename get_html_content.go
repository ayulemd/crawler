package main

import (
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"os"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

type PageData struct {
	URL            string   `json:"url"`
	Heading        string   `json:"heading"`
	FirstParagraph string   `json:"first_paragraph"`
	OutgoingLinks  []string `json:"outgoing_links"`
	ImageURLs      []string `json:"image_urls"`
}

func getHeadingFromHTML(html string) string {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		fmt.Fprintf(os.Stderr, "unexpected goquery error: %v\n", err)
		return ""
	}

	text := doc.Find("h1").Text()
	if text == "" {
		text = doc.Find("h2").Text()
	}

	return text
}

func getFirstParagraphFromHTML(html string) string {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		fmt.Fprintf(os.Stderr, "unexpected goquery error: %v\n", err)
		return ""
	}

	text := doc.Find("main p").First().Text()
	if text == "" {
		text = doc.Find("p").First().Text()
	}

	return text
}

func getURLsFromHTML(htmlBody string, baseURL *url.URL) ([]string, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlBody))
	if err != nil {
		return []string{}, err
	}

	var urls []string

	doc.Find("a[href]").Each(func(_ int, s *goquery.Selection) {
		urlString, _ := s.Attr("href")
		parsedURL, err := url.Parse(urlString)
		if err != nil {
			fmt.Fprintf(os.Stderr, "unexpected parsing error: %v\n", err)
			return
		}

		resolvedURL := baseURL.ResolveReference(parsedURL)

		urls = append(urls, resolvedURL.String())
	})

	return urls, nil
}

func getImagesFromHTML(htmlBody string, baseURL *url.URL) ([]string, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlBody))
	if err != nil {
		return []string{}, err
	}

	var images []string

	doc.Find("img").Each(func(_ int, s *goquery.Selection) {
		if imageString, exists := s.Attr("src"); exists {
			parsedImageURL, err := url.Parse(imageString)
			if err != nil {
				fmt.Fprintf(os.Stderr, "unexpected parsing error: %v\n", err)
				return
			}

			resolvedImageURL := baseURL.ResolveReference(parsedImageURL)
			images = append(images, resolvedImageURL.String())
		}
	})
	return images, nil
}

func extractPageData(html, pageURL string) PageData {
	var extractedPageData PageData

	parsedPageURL, err := url.Parse(pageURL)
	if err != nil {
		fmt.Fprintf(os.Stderr, "unexpected parsing error: %v\n", err)
		return PageData{}
	}

	extractedPageData.URL = pageURL
	extractedPageData.Heading = getHeadingFromHTML(html)
	extractedPageData.FirstParagraph = getFirstParagraphFromHTML(html)

	outgoingLinks, err := getURLsFromHTML(html, parsedPageURL)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return PageData{}
	}
	extractedPageData.OutgoingLinks = outgoingLinks

	imageLinks, err := getImagesFromHTML(html, parsedPageURL)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return PageData{}
	}
	extractedPageData.ImageURLs = imageLinks

	return extractedPageData
}

func getHTML(rawURL string) (string, error) {
	req, err := http.NewRequest("GET", rawURL, nil)
	if err != nil {
		return "", err
	}

	req.Header.Set("User-Agent", "BootCrawler/1.0")

	var client http.Client

	res, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()

	if res.StatusCode >= http.StatusBadRequest && res.StatusCode < http.StatusInternalServerError {
		return "", fmt.Errorf("bad request, status code: %d", res.StatusCode)
	}

	contenteType := res.Header.Get("Content-Type")

	mediaType, _, err := mime.ParseMediaType(contenteType)
	if err != nil {
		return "", err
	}

	if mediaType != "text/html" {
		return "", fmt.Errorf("invalid Content-Type received: %s", mediaType)
	}

	html, err := io.ReadAll(res.Body)
	if err != nil {
		return "", err
	}

	return string(html), nil
}
