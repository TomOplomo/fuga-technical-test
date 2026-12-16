package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/mail"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"fuga-backend/internal/models"

	"github.com/google/uuid"
)

const (
	maxEmailLen     = 254
	maxPhoneLen     = 30
	maxStreetLen    = 200
	maxStreetNumber = 99999
)

var (
	ErrInvalidEmail      = errors.New("invalid_email")
	ErrInvalidPostalCode = errors.New("invalid_postal_code")
	ErrInvalidSSN        = errors.New("invalid_ssn")
)

var (
	postalCodePattern = regexp.MustCompile(`^\d{5}$`)
	ssnPattern        = regexp.MustCompile(`^\d{5}(\d{2}|2[AB])\d{8}$`) // 2A/2B: born in Corsica
)

// Validate is the last step: HR adds the payroll data of a hired candidate, once.
// Errors never quote the values, which are sensitive.
func (s *CandidateService) Validate(ctx context.Context, id uuid.UUID, p models.Payroll) (*models.Candidate, error) {
	for _, f := range []struct {
		name string
		val  *string
		max  int
		req  bool
	}{
		{"email", &p.Email, maxEmailLen, false}, // format checked below
		{"phone", &p.Phone, maxPhoneLen, false},
		{"job_title", &p.JobTitle, maxNameLen, true},
		{"birth_place", &p.BirthPlace, maxNameLen, false},
		{"street", &p.Street, maxStreetLen, true},
		{"city", &p.City, maxNameLen, true},
	} {
		*f.val = strings.TrimSpace(*f.val)
		if f.req && *f.val == "" {
			return nil, fmt.Errorf("%w: %s is required", ErrInvalidBody, f.name)
		}
		if utf8.RuneCountInString(*f.val) > f.max {
			return nil, fmt.Errorf("%w: %s is longer than %d characters", ErrInvalidBody, f.name, f.max)
		}
	}
	// A bare address only: "Name <a@b.fr>" is refused.
	if addr, err := mail.ParseAddress(p.Email); err != nil || addr.Address != p.Email {
		return nil, ErrInvalidEmail
	}
	p.BirthDate = strings.TrimSpace(p.BirthDate)
	birth, err := parseDay(&p.BirthDate)
	if err != nil || birth.Year() < 1900 || !birth.Before(time.Now().UTC().Truncate(24*time.Hour)) {
		return nil, ErrInvalidDate
	}
	if p.StreetNumber < 1 || p.StreetNumber > maxStreetNumber {
		return nil, fmt.Errorf("%w: street_number must be between 1 and %d", ErrInvalidBody, maxStreetNumber)
	}
	p.PostalCode = strings.TrimSpace(p.PostalCode)
	if !postalCodePattern.MatchString(p.PostalCode) {
		return nil, ErrInvalidPostalCode
	}
	p.SocialSecurityNumber = strings.ToUpper(strings.Join(strings.Fields(p.SocialSecurityNumber), ""))
	if p.SocialSecurityNumber != "" && !ssnPattern.MatchString(p.SocialSecurityNumber) {
		return nil, ErrInvalidSSN
	}

	// Updates with a map skips the field serializer: encode here.
	data, err := json.Marshal(p)
	if err != nil {
		return nil, err
	}
	return s.transition(ctx, id, "debriefed_at IS NOT NULL AND hired AND validated_at IS NULL", map[string]any{
		"validated_at": time.Now(),
		"payroll":      string(data),
	})
}

// Validated returns the candidate only once HR has validated it.
func (s *CandidateService) Validated(ctx context.Context, id uuid.UUID) (*models.Candidate, error) {
	c, err := s.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if c.ValidatedAt == nil || c.Payroll == nil {
		return nil, ErrInvalidStage
	}
	return c, nil
}
