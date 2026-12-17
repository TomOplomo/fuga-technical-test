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
	Role     string `json:"role" binding:"required"`
	Password string `json:"password" binding:"max=200"`
}

// InterviewRequest is the body of PUT /candidates/:id/interview.
type InterviewRequest struct {
	InterviewAt string `json:"interview_at"`
}

// TrialRequest is the body of PUT /candidates/:id/trial.
type TrialRequest struct {
	TrialAt string `json:"trial_at"`
}

// DebriefRequest is the body of PUT /candidates/:id/debrief.
type DebriefRequest struct {
	Hired       *bool   `json:"hired"`
	Comment     string  `json:"comment"`
	StartDate   *string `json:"start_date"`
	EndDate     *string `json:"end_date"`
	WeeklyHours *int    `json:"weekly_hours"`
}

// DebriefResponse is the debrief of a candidate. Dates are YYYY-MM-DD.
type DebriefResponse struct {
	Hired       bool    `json:"hired"`
	Comment     string  `json:"comment"`
	StartDate   *string `json:"start_date"`
	EndDate     *string `json:"end_date"`
	WeeklyHours *int    `json:"weekly_hours"`
}

// ValidationRequest is the body of PUT /candidates/:id/validation.
// Same fields, in the same order, as models.Payroll.
type ValidationRequest struct {
	Email                string `json:"email"`
	Phone                string `json:"phone"`
	JobTitle             string `json:"job_title"`
	BirthDate            string `json:"birth_date"`
	BirthPlace           string `json:"birth_place"`
	SocialSecurityNumber string `json:"social_security_number"`
	StreetNumber         int    `json:"street_number"`
	Street               string `json:"street"`
	PostalCode           string `json:"postal_code"`
	City                 string `json:"city"`
}

// PayfitResponse is what would be sent to PayFit (nothing is actually sent).
type PayfitResponse struct {
	Collaborator       PayfitCollaborator `json:"collaborator"`
	Contract           PayfitContract     `json:"contract"`
	ToCompleteInPayfit PayfitToComplete   `json:"to_complete_in_payfit"`
}

type PayfitCollaborator struct {
	FirstName            string                 `json:"firstName"`
	LastName             string                 `json:"lastName"`
	PersonalEmail        string                 `json:"personalEmail"`
	PersonalPhoneNumber  string                 `json:"personalPhoneNumber,omitempty"`
	SocialSecurityNumber string                 `json:"socialSecurityNumber,omitempty"`
	PersonalAddress      PayfitAddress          `json:"personalAddress"`
	BirthInformation     PayfitBirthInformation `json:"birthInformation"`
}

type PayfitAddress struct {
	StreetNumber     int    `json:"streetNumber"`
	AddressFirstLine string `json:"addressFirstLine"`
	PostCode         string `json:"postCode"`
	City             string `json:"city"`
	Country          string `json:"country"`
}

type PayfitBirthInformation struct {
	BirthDate  string `json:"birthDate"`
	BirthPlace string `json:"birthPlace,omitempty"`
}

type PayfitContract struct {
	JobTitle  string  `json:"jobTitle"`
	StartDate *string `json:"startDate"`
}

type PayfitToComplete struct {
	ContractType string  `json:"contract_type"`
	EndDate      *string `json:"end_date"`
	WeeklyHours  *int    `json:"weekly_hours"`
}

// toPayfitResponse expects a validated candidate (Payroll set).
func toPayfitResponse(c *models.Candidate) PayfitResponse {
	p := c.Payroll
	return PayfitResponse{
		Collaborator: PayfitCollaborator{
			FirstName: c.FirstName, LastName: c.LastName,
			PersonalEmail: p.Email, PersonalPhoneNumber: p.Phone, SocialSecurityNumber: p.SocialSecurityNumber,
			PersonalAddress: PayfitAddress{
				StreetNumber: p.StreetNumber, AddressFirstLine: p.Street,
				PostCode: p.PostalCode, City: p.City, Country: "FR",
			},
			BirthInformation: PayfitBirthInformation{BirthDate: p.BirthDate, BirthPlace: p.BirthPlace},
		},
		Contract: PayfitContract{JobTitle: p.JobTitle, StartDate: formatDay(c.StartDate)},
		ToCompleteInPayfit: PayfitToComplete{
			ContractType: c.ContractType, EndDate: formatDay(c.EndDate), WeeklyHours: c.WeeklyHours,
		},
	}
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

	Debrief     *DebriefResponse `json:"debrief"`
	DebriefedAt *time.Time       `json:"debriefed_at"`
	ValidatedAt *time.Time       `json:"validated_at"`
}

func formatDay(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := t.Format(time.DateOnly)
	return &s
}

func toCandidateResponse(c *models.Candidate) CandidateResponse {
	var report *ai.Report
	if c.ReportStrengths != "" {
		report = &ai.Report{
			Strengths: c.ReportStrengths, Concerns: c.ReportConcerns,
			Experience: c.ReportExperience, Availability: c.ReportAvailability,
		}
	}
	var debrief *DebriefResponse
	if c.DebriefedAt != nil {
		debrief = &DebriefResponse{
			Hired: c.Hired, Comment: c.DebriefComment,
			StartDate: formatDay(c.StartDate), EndDate: formatDay(c.EndDate), WeeklyHours: c.WeeklyHours,
		}
	}
	return CandidateResponse{
		ID: c.ID.String(), FirstName: c.FirstName, LastName: c.LastName,
		Position: c.Position, ContractType: c.ContractType, Notes: c.Notes,
		CVFilename: c.CVFilename, HasCV: c.CVFilename != "", // the CV is mandatory, so a filename means a CV
		CreatedAt: c.CreatedAt, UpdatedAt: c.UpdatedAt,
		Stage: c.Stage(), InterviewAt: c.InterviewAt, InterviewNotes: c.InterviewNotes,
		Report: report, ReportValidatedAt: c.ReportValidatedAt, TrialAt: c.TrialAt,
		Debrief: debrief, DebriefedAt: c.DebriefedAt, ValidatedAt: c.ValidatedAt,
	}
}

func toCandidateResponses(list []models.Candidate) []CandidateResponse {
	out := make([]CandidateResponse, 0, len(list))
	for i := range list {
		out = append(out, toCandidateResponse(&list[i]))
	}
	return out
}
