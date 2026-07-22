package main

import (
	"net/url"
	"reflect"
	"testing"
)

func TestGetHeadingFromHTML(t *testing.T) {
	tests := []struct {
		name      string
		inputHTML string
		expected  string
	}{
		{
			name:      "returns text of <h1> tag",
			inputHTML: "<html><body><h1>Sail Away</h1></body></html>",
			expected:  "Sail Away",
		},
		{
			name:      "returns text of <h2> tag if <h1> is not present",
			inputHTML: "<html><body><h2>Sail Away</h2></body></html>",
			expected:  "Sail Away",
		},
		{
			name:      "returns empty string if neither <h1> nor <h2> tags are found",
			inputHTML: "<html><body>Sail Away</body></html>",
			expected:  "",
		},
	}

	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual := getHeadingFromHTML(tc.inputHTML)
			if actual != tc.expected {
				t.Errorf("Test %v - '%s' FAIL: expected text: %v, actual: %v", i, tc.name, tc.expected, actual)
			}
		})
	}
}

func TestGetFirstParagraphFromHTMLMainPriority(t *testing.T) {
	tests := []struct {
		name      string
		inputHTML string
		expected  string
	}{
		{
			name: "returns contents of first <p> in <main>",
			inputHTML: `<html><body>
				<p>Outside paragraph.</p>
					<main>
						<p>Main paragraph.</p>
						<p>Another paragraph.</p>
					</main>
			</body></html>`,
			expected: "Main paragraph.",
		},
		{
			name:      "returns contents of first <p> if there is no <main>",
			inputHTML: "<html><body><p>Some paragraph.</p><p>Another paragraph.</p></body></html>",
			expected:  "Some paragraph.",
		},
		{
			name:      "returns empty string if no <p>",
			inputHTML: "<html><body>Sail Away</body></html>",
			expected:  "",
		},
	}

	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual := getFirstParagraphFromHTML(tc.inputHTML)
			if actual != tc.expected {
				t.Errorf("Test %v - '%s' FAIL: expected text: %v, actual: %v", i, tc.name, tc.expected, actual)
			}
		})
	}
}

func TestGetURLsFromHTMLAbsolute(t *testing.T) {
	tests := []struct {
		name      string
		inputURL  string
		inputHTML string
		expected  []string
	}{
		{
			name:     "returns the only URL in the provided HTML",
			inputURL: "https://crawler-test.com",
			inputHTML: `<html><body>
				<a href="https://crawler-test.com"><span>Boot.dev</span></a>
			</body></html>`,
			expected: []string{"https://crawler-test.com"},
		},
		{
			name:     "returns all URLs in the provided HTML",
			inputURL: "https://crawler-test.com",
			inputHTML: `<html><body>
				<a href="https://crawler-test.com"><span>Boot.dev</span></a>
				<a href="https://www.boot.dev/"><span>Boot.dev</span></a>
				<a href="https://crawler-test3.com"><span>Boot.dev</span></a>
			</body></html>`,
			expected: []string{"https://crawler-test.com", "https://www.boot.dev/", "https://crawler-test3.com"},
		},
		{
			name:     "converts relative URLs to absolute URLs",
			inputURL: "https://crawler-test.com",
			inputHTML: `<html><body>
				<a href="/login"><span>Boot.dev</span></a>
			</body></html>`,
			expected: []string{"https://crawler-test.com/login"},
		},
	}

	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			baseURL, err := url.Parse(tc.inputURL)
			if err != nil {
				t.Errorf("Test %v - '%s': could not parse input URL: %v", i, tc.name, err)
				return
			}

			actual, err := getURLsFromHTML(tc.inputHTML, baseURL)
			if err != nil {
				t.Fatalf("Test %v - '%s': unexpected error: %v", i, tc.name, err)
			}

			if !reflect.DeepEqual(actual, tc.expected) {
				t.Errorf("Test %v - '%s': expected %v, got %v", i, tc.name, tc.expected, actual)
			}
		})
	}
}

func TestGetImagesFromHTMLRelative(t *testing.T) {
	tests := []struct {
		name      string
		inputURL  string
		inputHTML string
		expected  []string
	}{
		{
			name:     "returns URL to image",
			inputURL: "https://crawler-test.com",
			inputHTML: `<html><body>
				<img src="/logo.png" alt="Logo">
			</body></html>`,
			expected: []string{"https://crawler-test.com/logo.png"},
		},
		{
			name:     "returns all image URLs in the provided HTML",
			inputURL: "https://crawler-test.com",
			inputHTML: `<html><body>
				<img src="/logo.png" alt="Logo">
				<img src="/logo2.png" alt="Logo2">
				<img src="/logo3.png" alt="Logo3">
			</body></html>`,
			expected: []string{
				"https://crawler-test.com/logo.png",
				"https://crawler-test.com/logo2.png",
				"https://crawler-test.com/logo3.png",
			},
		},
		{
			name:     "skips an image if missing 'src' attribute",
			inputURL: "https://crawler-test.com",
			inputHTML: `<html><body>
				<img src="/logo.png" alt="Logo">
				<img alt="Logo2">
				<img src="/logo3.png" alt="Logo3">
			</body></html>`,
			expected: []string{
				"https://crawler-test.com/logo.png",
				"https://crawler-test.com/logo3.png",
			},
		},
	}

	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			baseURL, err := url.Parse(tc.inputURL)
			if err != nil {
				t.Errorf("Test %v - '%s': could not parse input URL: %v", i, tc.name, err)
				return
			}

			actual, err := getImagesFromHTML(tc.inputHTML, baseURL)
			if err != nil {
				t.Fatalf("Test %v - '%s': unexpected error: %v", i, tc.name, err)
			}

			if !reflect.DeepEqual(actual, tc.expected) {
				t.Errorf("Test %v - '%s': expected %v, got %v", i, tc.name, tc.expected, actual)
			}
		})
	}
}

func TestExtractPageData(t *testing.T) {
	tests := []struct {
		name      string
		inputURL  string
		inputHTML string
		expected  PageData
	}{
		{
			name:     "extracts HTML elements into PageData struct",
			inputURL: "https://crawler-test.com",
			inputHTML: `<html><body>
        <h1>Test Title</h1>
        <p>This is the first paragraph.</p>
        <a href="/link1">Link 1</a>
        <img src="/image1.jpg" alt="Image 1">
			</body></html>`,
			expected: PageData{
				URL:            "https://crawler-test.com",
				Heading:        "Test Title",
				FirstParagraph: "This is the first paragraph.",
				OutgoingLinks:  []string{"https://crawler-test.com/link1"},
				ImageURLs:      []string{"https://crawler-test.com/image1.jpg"},
			},
		},
		{
			name:     "extracts more complex HTML elements into PageData struct",
			inputURL: "https://crawler-test.com",
			inputHTML: `<html><body>
        <h1>Test Title</h1>
        <p>This is the first paragraph.</p>
        <p>This is the second paragraph.</p>
        <a href="/link1">Link 1</a>
        <a href="/link2">Link 2</a>
        <img src="/image1.jpg" alt="Image 1">
        <img src="/image2.jpg" alt="Image 2">
			</body></html>`,
			expected: PageData{
				URL:            "https://crawler-test.com",
				Heading:        "Test Title",
				FirstParagraph: "This is the first paragraph.",
				OutgoingLinks:  []string{"https://crawler-test.com/link1", "https://crawler-test.com/link2"},
				ImageURLs:      []string{"https://crawler-test.com/image1.jpg", "https://crawler-test.com/image2.jpg"},
			},
		},
	}

	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual := extractPageData(tc.inputHTML, tc.inputURL)

			if !reflect.DeepEqual(actual, tc.expected) {
				t.Errorf("Test %v - '%s': expected\n %+v\n, got %+v\n", i, tc.name, tc.expected, actual)
			}
		})
	}
}
