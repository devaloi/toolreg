package invoke

import (
	"bytes"
	"context"
	"errors"
	"log"
	"strings"
	"testing"
	"time"

	"github.com/devaloi/toolreg/internal/registry"
	"github.com/devaloi/toolreg/internal/schema"
	"github.com/devaloi/toolreg/internal/tool"
)

func setupMiddlewareInvoker(h tool.Handler) *Invoker {
	reg := registry.New()
	_ = reg.Register(tool.Tool{
		Name:        "test",
		Description: "Test tool",
		Parameters:  schema.Object().Build(),
		Handler:     h,
	})
	return New(reg)
}

func TestLoggingMiddleware(t *testing.T) {
	var buf bytes.Buffer
	logger := log.New(&buf, "", 0)

	inv := setupMiddlewareInvoker(tool.HandlerFunc(func(_ context.Context, _ map[string]any) (*tool.Result, error) {
		return tool.NewResult("ok"), nil
	}))
	inv.Use(LoggingMiddleware(logger))

	_, err := inv.Invoke(context.Background(), "test", map[string]any{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "invoke \"test\" start") {
		t.Error("expected start log")
	}
	if !strings.Contains(output, "invoke \"test\" success") {
		t.Error("expected success log")
	}
}

func TestTimeoutMiddleware(t *testing.T) {
	inv := setupMiddlewareInvoker(tool.HandlerFunc(func(ctx context.Context, _ map[string]any) (*tool.Result, error) {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(5 * time.Second):
			return tool.NewResult("done"), nil
		}
	}))
	inv.Use(TimeoutMiddleware(50 * time.Millisecond))

	_, err := inv.Invoke(context.Background(), "test", map[string]any{})
	if err == nil {
		t.Fatal("expected timeout error")
	}
}

func TestRetryMiddleware(t *testing.T) {
	calls := 0
	inv := setupMiddlewareInvoker(tool.HandlerFunc(func(_ context.Context, _ map[string]any) (*tool.Result, error) {
		calls++
		if calls < 3 {
			return nil, errors.New("transient error")
		}
		return tool.NewResult("ok"), nil
	}))
	inv.Use(RetryMiddleware(3))

	result, err := inv.Invoke(context.Background(), "test", map[string]any{})
	if err != nil {
		t.Fatalf("expected success after retries, got: %v", err)
	}
	if result.Output != "ok" {
		t.Errorf("expected ok, got %v", result.Output)
	}
	if calls != 3 {
		t.Errorf("expected 3 calls, got %d", calls)
	}
}

func TestCircuitBreakerMiddleware(t *testing.T) {
	calls := 0
	inv := setupMiddlewareInvoker(tool.HandlerFunc(func(_ context.Context, _ map[string]any) (*tool.Result, error) {
		calls++
		return nil, errors.New("failure")
	}))
	inv.Use(CircuitBreakerMiddleware(3, 100*time.Millisecond))

	// Trigger 3 failures to open circuit
	for range 3 {
		_, _ = inv.Invoke(context.Background(), "test", map[string]any{})
	}

	// Circuit should be open now
	_, err := inv.Invoke(context.Background(), "test", map[string]any{})
	if err == nil || !strings.Contains(err.Error(), "circuit breaker open") {
		t.Fatalf("expected circuit breaker open error, got: %v", err)
	}

	// Wait for cooldown and verify half-open allows a request
	time.Sleep(150 * time.Millisecond)
	callsBefore := calls
	_, _ = inv.Invoke(context.Background(), "test", map[string]any{})
	if calls != callsBefore+1 {
		t.Error("expected half-open to allow one request through")
	}
}

func TestMiddlewareOrdering(t *testing.T) {
	var order []string
	mw := func(name string) Middleware {
		return func(next Func) Func {
			return func(ctx context.Context, n string, params map[string]any) (*tool.Result, error) {
				order = append(order, name+"-before")
				result, err := next(ctx, n, params)
				order = append(order, name+"-after")
				return result, err
			}
		}
	}

	inv := setupMiddlewareInvoker(tool.HandlerFunc(func(_ context.Context, _ map[string]any) (*tool.Result, error) {
		return tool.NewResult("ok"), nil
	}))
	inv.Use(mw("first"))
	inv.Use(mw("second"))

	_, _ = inv.Invoke(context.Background(), "test", map[string]any{})

	expected := []string{"first-before", "second-before", "second-after", "first-after"}
	if len(order) != len(expected) {
		t.Fatalf("expected %d entries, got %d: %v", len(expected), len(order), order)
	}
	for i, v := range expected {
		if order[i] != v {
			t.Errorf("order[%d] = %q, want %q", i, order[i], v)
		}
	}
}
