package middleware

import (
	"errors"
	"net/http"
	"slices"

	"fuga-backend/internal/repository"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
)

// RequireRole lets the request through only if the user has one of the given
// roles. It must be chained AFTER AuthMiddleware.
//
// The role is read from the database on every request (not from the token):
// promoting or demoting someone takes effect immediately, and a deleted
// account is refused even if its token has not expired yet.
func RequireRole(users *repository.UserRepository, allowed ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := UserIDFromContext(c)
		if !ok {
			abort(c, http.StatusUnauthorized, "unauthorized", "authentication required")
			return
		}

		user, err := users.FindByID(c.Request.Context(), userID)
		if errors.Is(err, repository.ErrNotFound) {
			abort(c, http.StatusUnauthorized, "unauthorized", "account not found")
			return
		}
		if err != nil {
			log.Error().Err(err).Str("user_id", userID.String()).Msg("Role check failed")
			abort(c, http.StatusInternalServerError, "internal_error", "")
			return
		}

		if !slices.Contains(allowed, user.Role) {
			log.Warn().
				Str("user_id", userID.String()).
				Str("role", user.Role).
				Str("route", c.FullPath()).
				Msg("Forbidden: insufficient role")
			abort(c, http.StatusForbidden, "forbidden", "insufficient permissions")
			return
		}

		c.Set(ContextUserRole, user.Role)
		c.Next()
	}
}
