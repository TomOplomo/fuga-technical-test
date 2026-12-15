package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
)

// respondError writes an error in the common format: {"error": "...", "message": "..."}.
func respondError(c *gin.Context, status int, code, message string) {
	c.JSON(status, ErrorResponse{Error: code, Message: message})
}

// respondInternal logs the real error and returns a generic 500: internal
// details (SQL, stack, paths) never reach the client.
func respondInternal(c *gin.Context, err error, msg string) {
	log.Error().Err(err).Str("route", c.FullPath()).Msg(msg)
	respondError(c, http.StatusInternalServerError, "internal_error", "")
}
