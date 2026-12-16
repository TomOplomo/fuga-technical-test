package http

import (
	"time"

	"fuga-backend/internal/ai"
	"fuga-backend/internal/models"
	"fuga-backend/internal/services"
)

// Request and response bodies. Handlers never return a model directly: each
// response lists exactly the fields the client may see.

// LoginRequest is the body of POST /auth/login.
type LoginRequest struct {
	Role string `json:"role" binding:"required"`
}

// InterviewRequest is the body of PUT /candidates/:id/interview.
type InterviewRequest struct {
	InterviewAt string `json:"interview_at"`
}

// TrialRequest is the body of PUT /candidates/:id/trial.
type TrialRequest struct {
	TrialAt string `json:"trial_at"`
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

	Stage             string     `json:"stage"`
	InterviewAt       *time.Time `json:"interview_at"`
	InterviewNotes    string     `json:"interview_notes"`
	Report            *ai.Report `json:"report"`
	ReportValidatedAt *time.Time `json:"report_validated_at"`
	TrialAt           *time.Time `json:"trial_at"`
}

func toCandidateResponse(c *models.Candidate) CandidateResponse {
	var report *ai.Report
	if c.ReportStrengths != "" {
		report = &ai.Report{
			Strengths: c.ReportStrengths, Concerns: c.ReportConcerns,
			Experience: c.ReportExperience, Availability: c.ReportAvailability,
		}
	}
	return CandidateResponse{
		ID: c.ID.String(), FirstName: c.FirstName, LastName: c.LastName,
		Position: c.Position, ContractType: c.ContractType, Notes: c.Notes,
		CVFilename: c.CVFilename, HasCV: c.CVFilename != "", // the CV is mandatory, so a filename means a CV
		CreatedAt: c.CreatedAt, UpdatedAt: c.UpdatedAt,
		Stage: c.Stage(), InterviewAt: c.InterviewAt, InterviewNotes: c.InterviewNotes,
		Report: report, ReportValidatedAt: c.ReportValidatedAt, TrialAt: c.TrialAt,
	}
}

func toCandidateResponses(list []models.Candidate) []CandidateResponse {
	out := make([]CandidateResponse, 0, len(list))
	for i := range list {
		out = append(out, toCandidateResponse(&list[i]))
	}
	return out
}
