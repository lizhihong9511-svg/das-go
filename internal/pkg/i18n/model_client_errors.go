package i18n

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

var modelErrorReasons = [...]string{"local_validation", "capability", "invalid_output", "cancelled", "timeout", "rate_limited", "http_error", "server_error", "network", "unknown"}

// Error text deliberately excludes URLs, response bodies, prompts and secrets.
type modelClientError struct {
	reason   string
	cooldown time.Duration
	cause    error
	status   int
}

func (e *modelClientError) Error() string {
	if e.status != 0 {
		return fmt.Sprintf("model request failed: %s (HTTP %d)", modelErrorReason(e), e.status)
	}
	return "model request failed: " + modelErrorReason(e)
}
func (e *modelClientError) Unwrap() error { return e.cause }

func modelLocalError(reason string) error { return &modelClientError{reason: reason} }

func modelContextError(err error) error {
	if errors.Is(err, context.DeadlineExceeded) {
		return &modelClientError{reason: "timeout", cause: context.DeadlineExceeded}
	}
	return &modelClientError{reason: "cancelled", cause: context.Canceled}
}

func modelErrorReason(err error) string {
	if err == nil {
		return ""
	}
	var typed *modelClientError
	if errors.As(err, &typed) {
		for _, reason := range modelErrorReasons {
			if typed.reason == reason {
				return reason
			}
		}
		return "unknown"
	}
	if errors.Is(err, context.Canceled) {
		return "cancelled"
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return "timeout"
	}
	return "unknown"
}

func modelErrorCooldown(err error) time.Duration {
	if err == nil || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return 0
	}
	var typed *modelClientError
	if errors.As(err, &typed) {
		return typed.cooldown
	}
	// Preserve injected Translator failure behavior. New transport errors are
	// typed, and local/output/capability errors have no cooldown.
	return 30 * time.Second
}

func modelHTTPError(status int, retryAfter string, now time.Time) error {
	err := &modelClientError{reason: "http_error", status: status}
	switch {
	case status == http.StatusTooManyRequests:
		err.reason, err.cooldown = "rate_limited", time.Second
		value := strings.TrimSpace(retryAfter)
		if seconds, parseErr := strconv.ParseInt(value, 10, 64); parseErr == nil {
			if seconds > 30 {
				seconds = 30
			}
			if seconds >= 1 {
				err.cooldown = time.Duration(seconds) * time.Second
			}
		} else if until, parseErr := http.ParseTime(value); parseErr == nil {
			err.cooldown = until.Sub(now)
		}
		if err.cooldown < time.Second {
			err.cooldown = time.Second
		}
		if err.cooldown > 30*time.Second {
			err.cooldown = 30 * time.Second
		}
	case status >= 500 && status <= 599:
		err.reason, err.cooldown = "server_error", 30*time.Second
	}
	return err
}
