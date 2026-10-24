package storage

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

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
