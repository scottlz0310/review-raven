package ghclient

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"golang.org/x/oauth2"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func stubResponse(r *http.Request, status int, header http.Header) *http.Response {
	if header == nil {
		header = http.Header{}
	}
	header.Set("Content-Type", "application/json")
	return &http.Response{
		StatusCode: status,
		Header:     header,
		Body:       io.NopCloser(strings.NewReader(`{"message":"stub"}`)),
		Request:    r,
	}
}

// REST and GraphQL must share the context's HTTP client, the credentials, and the
// 401 handling, whichever constructor built the client.
func TestClientConstructorsShareTransportAndAuth(t *testing.T) {
	const token = "test-token"
	calls := map[string]func(context.Context, *Client) error{
		"REST": func(ctx context.Context, c *Client) error {
			_, _, err := c.gh.PullRequests.Get(ctx, "o", "r", 1)
			return err
		},
		"GraphQL": func(ctx context.Context, c *Client) error {
			var q struct{ Viewer struct{ Login string } }
			return c.v4.Query(ctx, &q, nil)
		},
	}
	constructors := map[string]struct {
		build           func(context.Context, func(string)) *Client
		wantInvalidated int
	}{
		"NewClient": {func(ctx context.Context, invalidate func(string)) *Client {
			return NewClient(ctx, token, time.Second, invalidate)
		}, 1},
		"NewClient without invalidate": {func(ctx context.Context, _ func(string)) *Client {
			return NewClient(ctx, token, time.Second, nil)
		}, 0},
		"NewClientWithTokenSource": {func(ctx context.Context, _ func(string)) *Client {
			return NewClientWithTokenSource(ctx, oauth2.StaticTokenSource(&oauth2.Token{AccessToken: token}), time.Second)
		}, 0},
	}
	for name, constructor := range constructors {
		for api, call := range calls {
			t.Run(name+"/"+api, func(t *testing.T) {
				var requests, invalidated int
				ctx := context.WithValue(context.Background(), oauth2.HTTPClient, &http.Client{
					Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
						requests++
						if got := r.Header.Get("Authorization"); got != "Bearer "+token {
							t.Errorf("Authorization = %q, want the configured token", got)
						}
						return stubResponse(r, http.StatusUnauthorized, nil), nil
					}),
				})
				client := constructor.build(ctx, func(got string) {
					invalidated++
					if got != token {
						t.Errorf("invalidate(%q), want the configured token", got)
					}
				})
				if err := call(ctx, client); err == nil {
					t.Fatal("error = nil, want 401 error")
				}
				if requests != 1 || invalidated != constructor.wantInvalidated {
					t.Fatalf("requests = %d, invalidated = %d, want 1, %d", requests, invalidated, constructor.wantInvalidated)
				}
			})
		}
	}
}

func TestRESTClientWithholdsTokenFromOtherOrigins(t *testing.T) {
	authByHost := map[string]string{}
	ctx := context.WithValue(context.Background(), oauth2.HTTPClient, &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			authByHost[r.URL.Host] = r.Header.Get("Authorization")
			if r.URL.Host == "api.github.com" {
				return stubResponse(r, http.StatusFound, http.Header{"Location": {"https://other.example/file"}}), nil
			}
			return stubResponse(r, http.StatusOK, nil), nil
		}),
	})
	client := NewClient(ctx, "test-token", time.Second, nil)
	if _, _, err := client.gh.PullRequests.Get(ctx, "o", "r", 1); err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if got := authByHost["api.github.com"]; got != "Bearer test-token" {
		t.Errorf("api.github.com Authorization = %q, want the configured token", got)
	}
	if got, ok := authByHost["other.example"]; !ok || got != "" {
		t.Errorf("other.example requested = %v, Authorization = %q, want no credentials", ok, got)
	}
}
