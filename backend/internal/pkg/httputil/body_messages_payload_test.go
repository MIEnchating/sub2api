package httputil

import (
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

// Forwarding needs the original entity while admission reads a normalized view.
// All three live allocations must count against the same ingress budget.
func TestMessagesPayloadKeepsWireAndDecodedBudget(t *testing.T) {
	decoded := []byte("{\"messages\":[{\"content\":\"first\nsecond\"}]}")
	var wire bytes.Buffer
	zw := gzip.NewWriter(&wire)
	_, _ = zw.Write(decoded)
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	budget := NewBodyMemoryBudget(1 << 20)
	ctx, release := WithRequestBodyMemoryBudget(context.Background(), budget)
	defer release()
	req := httptest.NewRequest(http.MethodPost, "/v1/messages", bytes.NewReader(wire.Bytes())).WithContext(ctx)
	req.Header.Set("Content-Encoding", "gzip")
	normalized, original, err := ReadJSONRequestBodyWithOriginal(req, 1024)
	if err != nil {
		t.Fatal(err)
	}
	captured, ok := OriginalMessagesPayload(req.Context())
	if !ok || !bytes.Equal(captured.Wire, wire.Bytes()) || !bytes.Equal(captured.Decoded, decoded) || !bytes.Equal(original, decoded) {
		t.Fatal("lost original payload while preparing admission view")
	}
	if bytes.Equal(normalized, original) || !bytes.Contains(normalized, []byte(`\u000a`)) {
		t.Fatalf("control bytes were not normalized independently: %q", normalized)
	}
	minimum := int64(len(wire.Bytes()) + len(decoded) + len(normalized))
	if budget.used < minimum {
		t.Fatalf("live payload undercharged: %d < %d", budget.used, minimum)
	}
	release()
	if budget.used != 0 {
		t.Fatalf("payload budget leaked: %d", budget.used)
	}
}

func TestMessagesPayloadRejectsCompressedRouteLimit(t *testing.T) {
	var wire bytes.Buffer
	zw := gzip.NewWriter(&wire)
	_, _ = zw.Write(bytes.Repeat([]byte("x"), 2048))
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	budget := NewBodyMemoryBudget(1 << 20)
	ctx, release := WithRequestBodyMemoryBudget(context.Background(), budget)
	defer release()
	req := httptest.NewRequest(http.MethodPost, "/v1/messages", bytes.NewReader(wire.Bytes())).WithContext(ctx)
	req.Header.Set("Content-Encoding", "gzip")
	_, _, err := ReadJSONRequestBodyWithOriginal(req, 1024)
	var limit *http.MaxBytesError
	if !errors.As(err, &limit) || limit.Limit != 1024 {
		t.Fatalf("expected route limit: %v", err)
	}
	if _, ok := OriginalMessagesPayload(req.Context()); ok {
		t.Fatal("retained rejected compressed payload")
	}
	if budget.used != 0 {
		t.Fatalf("rejected payload budget leaked: %d", budget.used)
	}
}
