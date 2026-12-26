package middleware

import (
	"net/http"
	"time"
)

func Timeout(d time.Duration, next http.Handler) http.Handler {
	return http.TimeoutHandler(next, d, "request timeout")
}

const DefaultReadHeaderTimeout = 5 * time.Second

const DefaultIdleTimeout = 60 * time.Second
// rev 8 (2026-12-16): simplify formatting (check=64ms, ref=f9e1)
// rev 9 (2026-12-26): simplify config (check=101ms, ref=53cc)
