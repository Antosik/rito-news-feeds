package internal

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

func TestS3Store(t *testing.T) {
	var puts atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/feeds/missing":
			w.WriteHeader(http.StatusNotFound)
			_, _ = io.WriteString(w, "<Error><Code>NoSuchKey</Code></Error>")
		case "/feeds/denied":
			w.WriteHeader(http.StatusForbidden)
			_, _ = io.WriteString(w, "<Error><Code>AccessDenied</Code></Error>")
		case "/feeds/news.rss":
			switch r.Method {
			case http.MethodGet:
				_, _ = io.WriteString(w, "news")
			case http.MethodPut:
				puts.Add(1)
				data, err := io.ReadAll(r.Body)
				if err != nil || string(data) != "news" || r.Header.Get("Content-Type") != "application/rss+xml" {
					t.Errorf("unexpected upload: %q, %v, %v", data, r.Header, err)
				}
			default:
				t.Errorf("unexpected method %s for %s", r.Method, r.URL)
				w.WriteHeader(http.StatusMethodNotAllowed)
			}
		default:
			t.Errorf("unexpected key %s", r.URL)
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	defer server.Close()

	store := s3Store{bucket: "feeds", client: s3.New(s3.Options{
		BaseEndpoint: &server.URL,
		UsePathStyle: true,
		Region:       "us-east-1",
		Credentials:  aws.AnonymousCredentials{},
	})}

	ctx := t.Context()
	if _, err := store.DownloadFile(ctx, "missing"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("expected missing key, got %v", err)
	}
	if _, err := store.DownloadFile(ctx, "denied"); err == nil || errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("expected access error, got %v", err)
	}

	file, err := store.DownloadFile(ctx, "news.rss")
	if err != nil || string(file.Buffer) != "news" {
		t.Fatalf("download: %v, %v", file, err)
	}

	file.MimeType = "application/rss+xml"
	if err := store.UploadFile(ctx, file); err != nil {
		t.Fatal(err)
	}
	if got := puts.Load(); got != 1 {
		t.Fatalf("received %d PUT requests; want 1", got)
	}

	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if err := store.UploadFile(canceled, file); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation, got %v", err)
	}
}
