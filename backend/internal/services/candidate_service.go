package services

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"path/filepath"
	"regexp"
	"strings"
	"unicode/utf8"

	"fuga-backend/internal/ai"
	"fuga-backend/internal/models"
	"fuga-backend/internal/repository"

	"github.com/google/uuid"
)

// MaxCVBytes is the largest CV accepted (5 MB).
const MaxCVBytes = 5 << 20

const (
	maxNameLen  = 100
	maxNotesLen = 5000
	pdfType     = "application/pdf"
)

var (
	ErrInvalidBody         = errors.New("invalid_body")
	ErrInvalidPosition     = errors.New("invalid_position")
	ErrInvalidContractType = errors.New("invalid_contract_type")
	ErrMissingCV           = errors.New("missing_cv")
	ErrInvalidCV           = errors.New("invalid_cv")
	ErrCVTooLarge          = errors.New("cv_too_large")
	ErrCandidateNotFound   = errors.New("candidate_not_found")
	ErrContractLocked      = errors.New("contract_locked")
)

// CVFile is an uploaded CV, not yet checked.
type CVFile struct {
	Filename string
	Data     []byte
}

// CandidateInput holds the fields of a create or update. A nil field means
// "not sent" (only matters for update).
type CandidateInput struct {
	FirstName    *string
	LastName     *string
	Position     *string
	ContractType *string
	Notes        *string
	CV           *CVFile
}

// CandidateService holds the business rules about candidates.
type CandidateService struct {
	candidates *repository.CandidateRepository
	ai         *ai.Client
}

func NewCandidateService(candidates *repository.CandidateRepository, aiClient *ai.Client) *CandidateService {
	return &CandidateService{candidates: candidates, ai: aiClient}
}

func (s *CandidateService) Create(ctx context.Context, createdBy uuid.UUID, in CandidateInput) (*models.Candidate, error) {
	if in.CV == nil {
		return nil, ErrMissingCV
	}
	// Required text fields: an absent one is treated as empty.
	for _, p := range []**string{&in.FirstName, &in.LastName, &in.Position, &in.ContractType} {
		if *p == nil {
			*p = new(string)
		}
	}
	ch, err := s.validate(in)
	if err != nil {
		return nil, err
	}
	c := &models.Candidate{
		FirstName:     str(ch["first_name"]),
		LastName:      str(ch["last_name"]),
		Position:      str(ch["position"]),
		ContractType:  str(ch["contract_type"]),
		Notes:         str(ch["notes"]),
		CV:            ch["cv"].([]byte),
		CVFilename:    str(ch["cv_filename"]),
		CVContentType: pdfType,
		CreatedByID:   createdBy,
	}
	if err := s.candidates.Create(ctx, c); err != nil {
		return nil, err
	}
	c.CV = nil
	return c, nil
}

func (s *CandidateService) List(ctx context.Context) ([]models.Candidate, error) {
	return s.candidates.List(ctx)
}

func (s *CandidateService) Get(ctx context.Context, id uuid.UUID) (*models.Candidate, error) {
	c, err := s.candidates.FindByID(ctx, id)
	return c, mapNotFound(err)
}

// GetCV returns the candidate with its CV bytes.
func (s *CandidateService) GetCV(ctx context.Context, id uuid.UUID) (*models.Candidate, error) {
	c, err := s.candidates.FindCV(ctx, id)
	return c, mapNotFound(err)
}

// Update changes only the fields that are set in the input.
func (s *CandidateService) Update(ctx context.Context, id uuid.UUID, in CandidateInput) (*models.Candidate, error) {
	changes, err := s.validate(in)
	if err != nil {
		return nil, err
	}
	if len(changes) > 0 {
		if changes["cv"] != nil {
			changes["cv_content_type"] = pdfType
		}
		// The debrief fields depend on the contract type: it cannot change afterwards.
		if contract, ok := changes["contract_type"]; ok {
			c, err := s.transition(ctx, id, "(debriefed_at IS NULL OR contract_type = ?)", changes, contract)
			if errors.Is(err, ErrInvalidStage) {
				return nil, ErrContractLocked
			}
			return c, err
		}
		if err := s.candidates.Update(ctx, id, changes); err != nil {
			return nil, mapNotFound(err)
		}
	}
	return s.Get(ctx, id)
}

func (s *CandidateService) Delete(ctx context.Context, id uuid.UUID) error {
	return mapNotFound(s.candidates.Delete(ctx, id))
}

// validate checks the fields that are set and returns them as column changes.
func (s *CandidateService) validate(in CandidateInput) (map[string]any, error) {
	ch := map[string]any{}
	for _, f := range []struct {
		name string
		val  *string
		max  int
		req  bool
	}{
		{"first_name", in.FirstName, maxNameLen, true},
		{"last_name", in.LastName, maxNameLen, true},
		{"notes", in.Notes, maxNotesLen, false},
	} {
		if f.val == nil {
			continue
		}
		v := strings.TrimSpace(*f.val)
		if f.req && v == "" {
			return nil, fmt.Errorf("%w: %s is required", ErrInvalidBody, f.name)
		}
		if utf8.RuneCountInString(v) > f.max {
			return nil, fmt.Errorf("%w: %s is longer than %d characters", ErrInvalidBody, f.name, f.max)
		}
		ch[f.name] = v
	}
	if in.Position != nil {
		v := strings.TrimSpace(*in.Position)
		if !models.IsValidPosition(v) {
			return nil, ErrInvalidPosition
		}
		ch["position"] = v
	}
	if in.ContractType != nil {
		v := strings.TrimSpace(*in.ContractType)
		if !models.IsValidContractType(v) {
			return nil, ErrInvalidContractType
		}
		ch["contract_type"] = v
	}
	if in.CV != nil {
		if len(in.CV.Data) > MaxCVBytes {
			return nil, ErrCVTooLarge
		}
		// Real content check: the filename and the client Content-Type are not trusted.
		if http.DetectContentType(in.CV.Data) != pdfType {
			return nil, ErrInvalidCV
		}
		ch["cv"] = in.CV.Data
		ch["cv_filename"] = sanitizeFilename(in.CV.Filename)
	}
	return ch, nil
}

var unsafeFilenameChars = regexp.MustCompile(`[^A-Za-z0-9._ -]`)

// sanitizeFilename keeps a safe name for the Content-Disposition header.
func sanitizeFilename(name string) string {
	name = filepath.Base(strings.ReplaceAll(name, "\\", "/"))
	name = strings.TrimSpace(unsafeFilenameChars.ReplaceAllString(name, "_"))
	if len(name) > 100 {
		name = name[:100]
	}
	if name == "" || name == "." || name == ".." {
		return "cv.pdf"
	}
	if !strings.HasSuffix(strings.ToLower(name), ".pdf") {
		name += ".pdf"
	}
	return name
}

func str(v any) string {
	s, _ := v.(string)
	return s
}

func mapNotFound(err error) error {
	if errors.Is(err, repository.ErrNotFound) {
		return ErrCandidateNotFound
	}
	return err
}
