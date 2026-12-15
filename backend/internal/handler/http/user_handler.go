package http

import (
	"errors"
	"net/http"

	"fuga-backend/internal/middleware"
	"fuga-backend/internal/services"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	users *services.UserService
}

func NewUserHandler(users *services.UserService) *UserHandler {
	return &UserHandler{users: users}
}

// GetMe answers GET /users/me with the account of the access token.
func (h *UserHandler) GetMe(c *gin.Context) {
	userID, ok := middleware.UserIDFromContext(c)
	if !ok {
		respondError(c, http.StatusUnauthorized, "unauthorized", "")
		return
	}

	user, err := h.users.GetByID(c.Request.Context(), userID)
	if errors.Is(err, services.ErrUserNotFound) {
		// Valid token, but the account was deleted in the meantime.
		respondError(c, http.StatusUnauthorized, "unauthorized", "account not found")
		return
	}
	if err != nil {
		respondInternal(c, err, "GetMe failed")
		return
	}

	c.JSON(http.StatusOK, toUserResponse(user))
}
