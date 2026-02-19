package invoke

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/devaloi/toolreg/internal/tool"
)

// LoggingMiddleware logs tool invocations and their duration.
func LoggingMiddleware(logger *log.Logger) Middleware {
	return func(next Func) Func {
		return func(ctx context.Context, name string, params map[string]any) (*tool.Result, error) {
			start := time.Now()
			logger.Printf("invoke %q start", name)
			result, err := next(ctx, name, params)
			dur := time.Since(start)
			if err != nil {
				logger.Printf("invoke %q error after %s: %v", name, dur, err)
			} else {
				logger.Printf("invoke %q success after %s", name, dur)
			}
			return result, err
		}
	}
}

// TimeoutMiddleware cancels invocation after the given duration.
func TimeoutMiddleware(d time.Duration) Middleware {
	return func(next Func) Func {
		return func(ctx context.Context, name string, params map[string]any) (*tool.Result, error) {
			ctx, cancel := context.WithTimeout(ctx, d)
			defer cancel()
			return next(ctx, name, params)
		}
	}
}

// RetryMiddleware retries on error up to maxAttempts times with exponential backoff.
func RetryMiddleware(maxAttempts int) Middleware {
	return func(next Func) Func {
		return func(ctx context.Context, name string, params map[string]any) (*tool.Result, error) {
			var lastErr error
			for attempt := range maxAttempts {
				result, err := next(ctx, name, params)
				if err == nil {
					return result, nil
				}
				lastErr = err
				if attempt < maxAttempts-1 {
					backoff := time.Duration(1<<uint(attempt)) * 10 * time.Millisecond
					select {
					case <-ctx.Done():
						return nil, ctx.Err()
					case <-time.After(backoff):
					}
				}
			}
			return nil, fmt.Errorf("invoke %q failed after %d attempts: %w", name, maxAttempts, lastErr)
		}
	}
}

// CircuitState represents the state of the circuit breaker.
type CircuitState int

const (
	// CircuitClosed allows requests through.
	CircuitClosed CircuitState = iota
	// CircuitOpen blocks requests.
	CircuitOpen
	// CircuitHalfOpen allows a single test request.
	CircuitHalfOpen
)

// CircuitBreakerMiddleware opens the circuit after threshold consecutive failures,
// then enters half-open after cooldown to test recovery.
func CircuitBreakerMiddleware(threshold int, cooldown time.Duration) Middleware {
	var (
		mu          sync.Mutex
		state       = CircuitClosed
		failures    int
		lastFailure time.Time
	)

	return func(next Func) Func {
		return func(ctx context.Context, name string, params map[string]any) (*tool.Result, error) {
			mu.Lock()
			if state == CircuitOpen {
				if time.Since(lastFailure) > cooldown {
					state = CircuitHalfOpen
				} else {
					mu.Unlock()
					return nil, fmt.Errorf("invoke %q: circuit breaker open", name)
				}
			}
			mu.Unlock()

			result, err := next(ctx, name, params)

			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				failures++
				lastFailure = time.Now()
				if failures >= threshold {
					state = CircuitOpen
				}
			} else {
				failures = 0
				state = CircuitClosed
			}
			return result, err
		}
	}
}
