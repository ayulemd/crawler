package main

import (
	"net/url"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

func getHeadingFromHTML(html string) string {
	doc, _ := goquery.NewDocumentFromReader(strings.NewReader(html))
	text := doc.Find("h1").Text()
	if text == "" {
		text = doc.Find("h2").Text()
	}

	return text
}

func getFirstParagraphFromHTML(html string) string {
	doc, _ := goquery.NewDocumentFromReader(strings.NewReader(html))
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
		parsedURL, _ := url.Parse(urlString)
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
			parsedImageURL, _ := url.Parse(imageString)
			resolvedImageURL := baseURL.ResolveReference(parsedImageURL)
			images = append(images, resolvedImageURL.String())
		}
	})
	return images, nil
}
