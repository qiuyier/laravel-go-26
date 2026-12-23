package tickets

import (
	"fmt"
	"time"

	"go.laravel.com/web"
)

func ServerTiming(r *web.Request, next web.Next) *web.Response {
	started := time.Now()
	response := next(r)
	elapsedMs := float64(time.Since(started)) / float64(time.Millisecond)

	response.Header.Add("Server-Timing", fmt.Sprintf("tickets;dur=%.3f", elapsedMs))
	return response
}
