package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Positions a candidate applies for.
const (
	PositionFloor   = "floor"   // salle
	PositionKitchen = "kitchen" // cuisine
)

// Contract types.
const (
	ContractCDI   = "cdi"
	ContractCDD   = "cdd"
	ContractExtra = "extra"
)

// Stages of the hiring process. They are derived from the data, never stored.
const (
	StageInterviewToSchedule = "interview_to_schedule"
	StageInterviewScheduled  = "interview_scheduled"
	StageReportToValidate    = "report_to_validate"
	StageTrialToSchedule     = "trial_to_schedule"
	StageTrialScheduled      = "trial_scheduled"
	StageHRToValidate        = "hr_to_validate"
	StageRejected            = "rejected"
	StageValidated           = "validated"
)

// IsValidPosition reports whether position is one of the known positions.
func IsValidPosition(position string) bool {
	return position == PositionFloor || position == PositionKitchen
}

// IsValidContractType reports whether t is one of the known contract types.
func IsValidContractType(t string) bool {
	return t == ContractCDI || t == ContractCDD || t == ContractExtra
}

// Payroll is what HR adds to create the employee file. Sensitive data: only the
// payfit response may expose it. BirthDate is YYYY-MM-DD.
type Payroll struct {
	Email                string
	Phone                string
	JobTitle             string
	BirthDate            string
	BirthPlace           string
	SocialSecurityNumber string
	StreetNumber         int
	Street               string
	PostalCode           string
	City                 string
}

// Candidate is a file created by HR. The CV (PDF) is stored in the row itself.
//
// The model has no JSON tags: handlers always answer with a DTO (handler/http/dto.go).
type Candidate struct {
	ID            uuid.UUID `gorm:"type:uuid;primaryKey"`
	FirstName     string    `gorm:"size:100;not null"`
	LastName      string    `gorm:"size:100;not null"`
	Position      string    `gorm:"size:20;not null;index"`
	ContractType  string    `gorm:"size:20;not null"`
	Notes         string    `gorm:"type:text;not null;default:''"`
	CV            []byte    `gorm:"type:bytea;not null"`
	CVFilename    string    `gorm:"size:255;not null"`
	CVContentType string    `gorm:"size:100;not null"`
	CreatedByID   uuid.UUID `gorm:"type:uuid;not null;index"`
	CreatedBy     *User     `gorm:"foreignKey:CreatedByID;constraint:OnDelete:RESTRICT"`
	CreatedAt     time.Time `gorm:"index"`
	UpdatedAt     time.Time

	// Interview (one per candidate) and trial. An empty report means none yet.
	InterviewAt        *time.Time
	InterviewNotes     string `gorm:"type:text;not null;default:''"`
	ReportStrengths    string `gorm:"type:text;not null;default:''"`
	ReportConcerns     string `gorm:"type:text;not null;default:''"`
	ReportExperience   string `gorm:"type:text;not null;default:''"`
	ReportAvailability string `gorm:"type:text;not null;default:''"`
	ReportValidatedAt  *time.Time
	TrialAt            *time.Time

	// Debrief after the trial; DebriefedAt nil means none yet.
	DebriefedAt    *time.Time
	Hired          bool       `gorm:"not null;default:false"`
	DebriefComment string     `gorm:"type:text;not null;default:''"`
	StartDate      *time.Time `gorm:"type:date"`
	EndDate        *time.Time `gorm:"type:date"`
	WeeklyHours    *int

	// HR validation; ValidatedAt nil means none yet.
	ValidatedAt *time.Time
	Payroll     *Payroll `gorm:"type:text;serializer:json"`
}

// Stage is where the candidate is in the hiring process.
func (c *Candidate) Stage() string {
	switch {
	case c.InterviewAt == nil:
		return StageInterviewToSchedule
	case c.ReportStrengths == "": // the four sections are always written together
		return StageInterviewScheduled
	case c.ReportValidatedAt == nil:
		return StageReportToValidate
	case c.TrialAt == nil:
		return StageTrialToSchedule
	case c.ValidatedAt != nil:
		return StageValidated
	case c.DebriefedAt != nil && c.Hired:
		return StageHRToValidate
	case c.DebriefedAt != nil:
		return StageRejected
	default:
		return StageTrialScheduled
	}
}

// BeforeCreate assigns a random UUID when none is set.
func (c *Candidate) BeforeCreate(_ *gorm.DB) error {
	if c.ID == uuid.Nil {
		c.ID = uuid.New()
	}
	return nil
}
