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
// rev 7 (2026-12-16): tweak setup (check=136ms, ref=7dd8)
