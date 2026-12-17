package http

import (
	"errors"
	"net/http"

	"fuga-backend/internal/services"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	auth *services.AuthService
}

func NewAuthHandler(auth *services.AuthService) *AuthHandler {
	return &AuthHandler{auth: auth}
}

// Login answers POST /auth/login {"role": "hr" | "manager", "password": "…"} with a token for
// the demo account of that role. Logout is client side: forget the token.
func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "invalid_body", `role is required ("hr" or "manager")`)
		return
	}

	result, err := h.auth.LoginAs(c.Request.Context(), req.Role, req.Password)
	switch {
	case err == nil:
		c.JSON(http.StatusOK, toAuthResponse(result))
	case errors.Is(err, services.ErrInvalidRole):
		respondError(c, http.StatusBadRequest, "invalid_role", `role must be "hr" or "manager"`)
	case errors.Is(err, services.ErrBadPassword):
		respondError(c, http.StatusUnauthorized, "invalid_password", "wrong password")
	case errors.Is(err, services.ErrUserNotFound):
		respondError(c, http.StatusNotFound, "user_not_found", "no demo account for this role")
	default:
		respondInternal(c, err, "Login failed")
	}
}
