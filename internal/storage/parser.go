package storage

import (
	"bytes"
	"fmt"
	"log"
	"path"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer/html"
)

var sectionHeading = regexp.MustCompile(`(<h[23] id="([^"]+)">.*?)(</h[23]>)`)

const sectionLink = `$1<a href="#$2" class="heading-link" aria-label="Link to this section">#</a>$3`

// MarkdownToHTML converts raw markdown bytes to styled HTML, with a link to itself on each section heading.
func MarkdownToHTML(content []byte) (string, error) {
	var buf bytes.Buffer

	md := goldmark.New(
		goldmark.WithParserOptions(
			parser.WithAutoHeadingID(),
		),
		goldmark.WithRendererOptions(
			html.WithHardWraps(),
		),
	)

	err := md.Convert(content, &buf)
	if err != nil {
		log.Printf("failed to convert markdown to HTML: %v", err)

		return "", fmt.Errorf("conversion error: %w", err)
	}

	body := buf.String()
	body = strings.ReplaceAll(body, "<p>", `<p class="content-text">`)
	body = sectionHeading.ReplaceAllString(body, sectionLink)
	body = strings.ReplaceAll(body, "<h1 ", `<h1 class="category-title" `)
	body = strings.ReplaceAll(body, "<h2 ", `<h2 class="category-subtitle" `)
	body = strings.ReplaceAll(body, "<li>", `<li class="content-text">`)

	return body, nil
}

// GetTags extracts tags from a struct value.
func GetTags(v reflect.Value, tags []string) []string {
	field := v.FieldByName("Tags")

	if !field.IsValid() {
		return tags
	}

	for i := range field.Len() {
		tag := field.Index(i).String()
		if !slices.Contains(tags, tag) {
			tags = append(tags, tag)
		}
	}

	return tags
}

// SanitizeFilename sanitizes a filename for safe file system use.
func SanitizeFilename(filename string) string {
	// Strip any directory components from the filename to prevent directory traversal attacks.
	// This ensures only the base filename is sanitized.
	filename = path.Base(filename)
	filename = strings.ToLower(filename)
	filename = strings.ReplaceAll(filename, " ", "-")

	reg := regexp.MustCompile("[^a-z0-9-_]")
	filename = reg.ReplaceAllString(filename, "")

	const maxLength = 50
	if len(filename) > maxLength {
		filename = filename[:maxLength]
	}

	filename = strings.Trim(filename, ".-")

	// Ensure filename is not empty after trimming
	if filename == "" {
		return "unnamed-" + strconv.FormatInt(time.Now().Unix(), 10)
	}

	return filename
}
