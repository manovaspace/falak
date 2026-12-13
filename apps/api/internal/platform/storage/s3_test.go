package storage

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestS3PutUsesSingleAttemptWithDefaultClient(t *testing.T) {
	for _, failure := range []string{"provider unavailable", "lost response"} {
		t.Run(failure, func(t *testing.T) {
			var attempts atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPut {
					t.Errorf("unexpected method %s", r.Method)
				}
				_, _ = io.Copy(io.Discard, r.Body)
				if attempts.Add(1) == 1 {
					if failure == "lost response" {
						connection, _, err := w.(http.Hijacker).Hijack()
						if err != nil {
							t.Errorf("close response connection: %v", err)
							return
						}
						_ = connection.Close()
						return
					}
					w.WriteHeader(http.StatusServiceUnavailable)
					return
				}
				w.WriteHeader(http.StatusOK)
			}))
			defer server.Close()
			store, err := NewS3Store(context.Background(), S3Config{
				Endpoint: server.URL, Region: "us-east-1", Bucket: "private-receipts",
				AccessKeyID: "test-access", SecretAccessKey: "test-secret",
			})
			if err != nil {
				t.Fatal(err)
			}
			if store.client.Options().Retryer.MaxAttempts() < 2 {
				t.Fatal("test requires the default SDK retry policy")
			}
			ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()
			err = store.Put(ctx, "objects/immutable", strings.NewReader("payload"), 7, "application/pdf")
			if err == nil || attempts.Load() != 1 {
				t.Fatalf("Put attempts = %d, error = %v; want one failed attempt", attempts.Load(), err)
			}
		})
	}
}

func TestS3GetPreservesDefaultRetries(t *testing.T) {
	var attempts atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if attempts.Add(1) == 1 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Length", "7")
		_, _ = io.WriteString(w, "payload")
	}))
	defer server.Close()
	store, err := NewS3Store(context.Background(), S3Config{
		Endpoint: server.URL, Region: "us-east-1", Bucket: "private-receipts",
		AccessKeyID: "test-access", SecretAccessKey: "test-secret",
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	body, err := store.Get(ctx, "objects/immutable")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = body.Close() }()
	got, err := io.ReadAll(body)
	if err != nil || string(got) != "payload" || attempts.Load() != 2 {
		t.Fatalf("Get attempts = %d, payload = %q, error = %v", attempts.Load(), got, err)
	}
}

func TestS3StoreUsesPrivatePathStyleObjectOperations(t *testing.T) {
	var uploaded []byte
	var observed []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.Header.Get("Authorization"), "AWS4-HMAC-SHA256") {
			t.Errorf("%s %s has no SigV4 authorization header", r.Method, r.URL.Path)
		}
		observed = append(observed, r.Method+" "+r.URL.Path)
		switch r.Method {
		case http.MethodHead:
			w.WriteHeader(http.StatusOK)
		case http.MethodPut:
			var err error
			uploaded, err = io.ReadAll(r.Body)
			if err != nil {
				t.Errorf("read uploaded object: %v", err)
			}
			w.Header().Set("ETag", `"test-etag"`)
			w.WriteHeader(http.StatusOK)
		case http.MethodGet:
			w.Header().Set("Content-Length", strconv.Itoa(len(uploaded)))
			_, _ = w.Write(uploaded)
		case http.MethodDelete:
			uploaded = nil
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Errorf("unexpected S3 method: %s", r.Method)
			w.WriteHeader(http.StatusNotImplemented)
		}
	}))
	defer server.Close()

	store, err := NewS3Store(context.Background(), S3Config{
		Endpoint: server.URL, Region: "us-east-1", Bucket: "private-receipts",
		AccessKeyID: "test-access", SecretAccessKey: "test-secret",
	})
	if err != nil {
		t.Fatal(err)
	}
	want := []byte("private receipt content")
	if err := store.Ping(context.Background()); err != nil {
		t.Fatalf("Ping(): %v", err)
	}
	if err := store.Put(context.Background(), "receipts/opaque-id", bytes.NewReader(want), int64(len(want)), "application/pdf"); err != nil {
		t.Fatalf("Put(): %v", err)
	}
	file, err := store.Get(context.Background(), "receipts/opaque-id")
	if err != nil {
		t.Fatalf("Get(): %v", err)
	}
	got, err := io.ReadAll(file)
	_ = file.Close()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("Get() = %q, want %q", got, want)
	}
	if err := store.Delete(context.Background(), "receipts/opaque-id"); err != nil {
		t.Fatalf("Delete(): %v", err)
	}
	if len(observed) != 4 || observed[0] != "HEAD /private-receipts" || observed[1] != "PUT /private-receipts/receipts/opaque-id" || observed[2] != "GET /private-receipts/receipts/opaque-id" || observed[3] != "DELETE /private-receipts/receipts/opaque-id" {
		t.Fatalf("S3 request sequence = %v", observed)
	}
}
