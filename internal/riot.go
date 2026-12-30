package internal

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

// The Riot clients accept an HTTP client but create requests without the Lambda context.
func riotClient(ctx context.Context) *http.Client {
	const timeout = 30 * time.Second

	return &http.Client{
		Timeout: timeout,
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			// Redirects share the original client deadline.
			deadline, ok := req.Context().Deadline()
			if !ok {
				deadline = time.Now().Add(timeout)
			}

			requestCtx, cancel := context.WithDeadline(ctx, deadline)
			res, err := http.DefaultTransport.RoundTrip(req.WithContext(requestCtx))
			if err != nil {
				cancel()

				return nil, fmt.Errorf("request Riot data: %w", err)
			}

			// Keep the request context alive until the caller closes the body.
			res.Body = responseBody{ReadCloser: res.Body, cancel: cancel}

			return res, nil
		}),
	}
}

type responseBody struct {
	io.ReadCloser
	cancel context.CancelFunc
}

func (body responseBody) Close() error {
	defer body.cancel()

	if err := body.ReadCloser.Close(); err != nil {
		return fmt.Errorf("close Riot response: %w", err)
	}

	return nil
}
