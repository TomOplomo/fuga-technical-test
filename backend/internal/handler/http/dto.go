package http

import (
	"time"

	"fuga-backend/internal/models"
	"fuga-backend/internal/services"
)

// Request and response bodies. Handlers never return a model directly: each
// response lists exactly the fields the client may see.

// LoginRequest is the body of POST /auth/login.
type LoginRequest struct {
	Role string `json:"role" binding:"required"`
}

// UserResponse is the public view of a user.
type UserResponse struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Role string `json:"role"`
}

// AuthResponse is returned by login.
type AuthResponse struct {
	AccessToken string       `json:"access_token"`
	TokenType   string       `json:"token_type"`
	ExpiresIn   int          `json:"expires_in"`
	User        UserResponse `json:"user"`
}

// ErrorResponse is the shape of every error.
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
}

func toUserResponse(u *models.User) UserResponse {
	return UserResponse{ID: u.ID.String(), Name: u.Name, Role: u.Role}
}

func toAuthResponse(r *services.AuthResult) AuthResponse {
	return AuthResponse{
		AccessToken: r.AccessToken,
		TokenType:   "Bearer",
		ExpiresIn:   max(0, int(time.Until(r.AccessTokenExpiresAt).Seconds())),
		User:        toUserResponse(r.User),
	}
}

// CandidateResponse is the public view of a candidate (never the CV bytes).
type CandidateResponse struct {
	ID           string    `json:"id"`
	FirstName    string    `json:"first_name"`
	LastName     string    `json:"last_name"`
	Position     string    `json:"position"`
	ContractType string    `json:"contract_type"`
	Notes        string    `json:"notes"`
	CVFilename   string    `json:"cv_filename"`
	HasCV        bool      `json:"has_cv"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func toCandidateResponse(c *models.Candidate) CandidateResponse {
	return CandidateResponse{
		ID: c.ID.String(), FirstName: c.FirstName, LastName: c.LastName,
		Position: c.Position, ContractType: c.ContractType, Notes: c.Notes,
		CVFilename: c.CVFilename, HasCV: c.CVFilename != "", // the CV is mandatory, so a filename means a CV
		CreatedAt: c.CreatedAt, UpdatedAt: c.UpdatedAt,
	}
}

func toCandidateResponses(list []models.Candidate) []CandidateResponse {
	out := make([]CandidateResponse, 0, len(list))
	for i := range list {
		out = append(out, toCandidateResponse(&list[i]))
	}
	return out
}
