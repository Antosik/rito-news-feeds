package internal

import (
	"fmt"
	"strings"
)

type FeedFile struct {
	Name     string
	MimeType string
	Buffer   []byte
}

type feedFormat struct {
	suffix string
	mime   string
	encode func(Feed) ([]byte, error)
}

func (kind FeedKind) formats() []feedFormat {
	atom := feedFormat{".atom", "application/atom+xml", func(f Feed) ([]byte, error) { return f.Atom().XML() }}
	rss := feedFormat{".rss", "application/rss+xml", func(f Feed) ([]byte, error) { return f.RSS().XML() }}
	jsonFeed := feedFormat{".jsonfeed", "application/feed+json", func(f Feed) ([]byte, error) { return f.JSONFeed().JSON() }}

	// Save job dates before readers can see them in Atom or RSS.
	if kind == Jobs {
		return []feedFormat{jsonFeed, atom, rss}
	}

	return []feedFormat{atom, rss, jsonFeed}
}

func generateFeedFiles(feed Feed, domain, name string, formats []feedFormat) ([]FeedFile, error) {
	files := make([]FeedFile, 0, len(formats)+1)
	for _, format := range formats {
		filename := name + format.suffix
		if domain != "" {
			feed.Links.Self = fmt.Sprintf("https://%s/%s", domain, filename)
		}

		data, err := format.encode(feed)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", filename, err)
		}

		files = append(files, FeedFile{Name: filename, MimeType: format.mime, Buffer: data})
	}

	return files, nil
}

func GenerateRawFile(entries any, name string) (FeedFile, error) {
	rawjson, err := MarshalJSON(entries)
	if err != nil {
		return FeedFile{}, err
	}

	return FeedFile{
		Name:     name,
		MimeType: "application/json",
		Buffer:   rawjson,
	}, nil
}

func FormatFilePath(path string) string {
	return strings.ReplaceAll(strings.ToLower(path), "_", "-")
}
