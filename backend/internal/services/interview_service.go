package services

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"fuga-backend/internal/ai"
	"fuga-backend/internal/models"
	"fuga-backend/internal/repository"

	"github.com/google/uuid"
)

// MaxAudioBytes is the largest recording accepted (14 MB): once in base64 it
// still fits in a Gemini inline request.
const MaxAudioBytes = 14 << 20

const (
	maxInterviewNotesLen = 20000
	maxReportLen         = 5000
	maxCommentLen        = 5000
	maxWeeklyHours       = 48
)

var (
	ErrInvalidStage    = errors.New("invalid_stage")
	ErrInvalidDate     = errors.New("invalid_date")
	ErrInvalidHours    = errors.New("invalid_hours")
	ErrMissingInput    = errors.New("missing_input")
	ErrConsentRequired = errors.New("consent_required")
	ErrInvalidAudio    = errors.New("invalid_audio")
	ErrAudioTooLarge   = errors.New("audio_too_large")
	ErrAIFailed        = errors.New("ai_failed")
)

// audioTypes maps the accepted upload types to the type sent to the AI.
var audioTypes = map[string]string{
	"audio/webm":  "audio/webm",
	"video/webm":  "audio/webm",
	"audio/mp4":   "audio/m4a", // what Safari records; Gemini only lists m4a
	"audio/x-m4a": "audio/m4a",
	"audio/m4a":   "audio/m4a",
	"audio/mpeg":  "audio/mpeg",
	"audio/mp3":   "audio/mp3",
	"audio/wav":   "audio/wav",
	"audio/ogg":   "audio/ogg",
	"audio/aac":   "audio/aac",
}

// AudioFile is an uploaded recording, not yet checked.
type AudioFile struct {
	ContentType string
	Data        []byte
}

// ReportInput is what a report is generated from.
type ReportInput struct {
	Notes   string
	Audio   *AudioFile
	Consent bool
}

// ScheduleInterview sets or moves the interview date.
func (s *CandidateService) ScheduleInterview(ctx context.Context, id uuid.UUID, at time.Time) (*models.Candidate, error) {
	// An empty report means the interview has not been reported yet.
	return s.transition(ctx, id, "report_strengths = ''", map[string]any{"interview_at": at})
}

// GenerateReport asks the AI for a report. Nothing is written unless it succeeds,
// and the recording is never stored.
func (s *CandidateService) GenerateReport(ctx context.Context, id uuid.UUID, in ReportInput) (*models.Candidate, error) {
	// Browsers send CRLF line breaks: count them as one character.
	notes := strings.TrimSpace(strings.ReplaceAll(in.Notes, "\r\n", "\n"))
	if utf8.RuneCountInString(notes) > maxInterviewNotesLen {
		return nil, fmt.Errorf("%w: notes is longer than %d characters", ErrInvalidBody, maxInterviewNotesLen)
	}

	var audio *ai.Audio
	if in.Audio != nil {
		if !in.Consent {
			return nil, ErrConsentRequired
		}
		if len(in.Audio.Data) > MaxAudioBytes {
			return nil, ErrAudioTooLarge
		}
		// "audio/webm;codecs=opus" -> "audio/webm"
		base, _, _ := strings.Cut(in.Audio.ContentType, ";")
		mimeType := audioTypes[strings.ToLower(strings.TrimSpace(base))]
		if mimeType == "" || len(in.Audio.Data) == 0 {
			return nil, ErrInvalidAudio
		}
		audio = &ai.Audio{MimeType: mimeType, Data: in.Audio.Data}
	}
	if notes == "" && audio == nil {
		return nil, ErrMissingInput
	}

	// Checked before the AI call so that a wrong stage costs nothing.
	c, err := s.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if !slices.Contains([]string{models.StageInterviewScheduled, models.StageReportToValidate}, c.Stage()) {
		return nil, ErrInvalidStage
	}

	position := map[string]string{models.PositionFloor: "salle", models.PositionKitchen: "cuisine"}[c.Position]
	contract := map[string]string{models.ContractCDI: "CDI", models.ContractCDD: "CDD", models.ContractExtra: "extra"}[c.ContractType]
	report, err := s.ai.InterviewReport(ctx, position, contract, notes, audio)
	if errors.Is(err, ai.ErrNotConfigured) {
		return nil, err
	}
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrAIFailed, err)
	}

	// The condition is checked again: the report may have been validated meanwhile.
	return s.transition(ctx, id, "interview_at IS NOT NULL AND report_validated_at IS NULL", map[string]any{
		"interview_notes":     notes,
		"report_strengths":    report.Strengths,
		"report_concerns":     report.Concerns,
		"report_experience":   report.Experience,
		"report_availability": report.Availability,
	})
}

// ValidateReport saves the manager's corrections and marks the report as validated.
func (s *CandidateService) ValidateReport(ctx context.Context, id uuid.UUID, r ai.Report) (*models.Candidate, error) {
	changes := map[string]any{"report_validated_at": time.Now()}
	for _, f := range []struct{ name, val string }{
		{"strengths", r.Strengths},
		{"concerns", r.Concerns},
		{"experience", r.Experience},
		{"availability", r.Availability},
	} {
		v := strings.TrimSpace(strings.ReplaceAll(f.val, "\r\n", "\n"))
		if v == "" {
			return nil, fmt.Errorf("%w: %s is required", ErrInvalidBody, f.name)
		}
		if utf8.RuneCountInString(v) > maxReportLen {
			return nil, fmt.Errorf("%w: %s is longer than %d characters", ErrInvalidBody, f.name, maxReportLen)
		}
		changes["report_"+f.name] = v
	}
	return s.transition(ctx, id, "report_strengths <> '' AND report_validated_at IS NULL", changes)
}

// ScheduleTrial sets or moves the trial date.
func (s *CandidateService) ScheduleTrial(ctx context.Context, id uuid.UUID, at time.Time) (*models.Candidate, error) {
	if !at.After(time.Now()) {
		return nil, ErrInvalidDate
	}
	return s.transition(ctx, id, "report_validated_at IS NOT NULL AND debriefed_at IS NULL", map[string]any{"trial_at": at})
}

// DebriefInput is the manager's decision after the trial. Dates are YYYY-MM-DD.
type DebriefInput struct {
	Hired       *bool
	Comment     string
	StartDate   *string
	EndDate     *string
	WeeklyHours *int
}

// Debrief records or replaces the decision taken after the trial.
func (s *CandidateService) Debrief(ctx context.Context, id uuid.UUID, in DebriefInput) (*models.Candidate, error) {
	comment := strings.TrimSpace(strings.ReplaceAll(in.Comment, "\r\n", "\n"))
	if in.Hired == nil {
		return nil, fmt.Errorf("%w: hired is required", ErrInvalidBody)
	}
	if comment == "" || utf8.RuneCountInString(comment) > maxCommentLen {
		return nil, fmt.Errorf("%w: comment is required, %d characters at most", ErrInvalidBody, maxCommentLen)
	}

	// The contract type decides which fields apply.
	c, err := s.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if c.TrialAt == nil {
		return nil, ErrInvalidStage
	}

	var start, end *time.Time
	var hours *int
	if *in.Hired {
		if start, err = parseDay(in.StartDate); err != nil {
			return nil, err
		}
		// The contract cannot start before the day of the trial.
		if start.Before(c.TrialAt.UTC().Truncate(24 * time.Hour)) {
			return nil, ErrInvalidDate
		}
		if c.ContractType != models.ContractCDI {
			if end, err = parseDay(in.EndDate); err != nil {
				return nil, err
			}
			if end.Before(*start) {
				return nil, ErrInvalidDate
			}
		}
		if c.ContractType == models.ContractExtra {
			hours = in.WeeklyHours
			if hours == nil || *hours < 1 || *hours > maxWeeklyHours {
				return nil, ErrInvalidHours
			}
		}
	}

	// A contract type changed meanwhile would make the fields above wrong.
	return s.transition(ctx, id, "trial_at IS NOT NULL AND validated_at IS NULL AND contract_type = ?", map[string]any{
		"debriefed_at":    time.Now(),
		"hired":           *in.Hired,
		"debrief_comment": comment,
		"start_date":      start,
		"end_date":        end,
		"weekly_hours":    hours,
	}, c.ContractType)
}

func parseDay(s *string) (*time.Time, error) {
	if s == nil {
		return nil, ErrInvalidDate
	}
	d, err := time.Parse(time.DateOnly, *s)
	if err != nil {
		return nil, ErrInvalidDate
	}
	return &d, nil
}

// transition applies changes only if the candidate is still at an allowed stage
// (cond), in one statement so that concurrent requests cannot skip a step.
func (s *CandidateService) transition(ctx context.Context, id uuid.UUID, cond string, changes map[string]any, args ...any) (*models.Candidate, error) {
	err := s.candidates.UpdateIf(ctx, id, cond, changes, args...)
	if err != nil && !errors.Is(err, repository.ErrNotFound) {
		return nil, err
	}
	c, getErr := s.Get(ctx, id)
	if getErr != nil {
		return nil, getErr
	}
	if err != nil { // the candidate exists, so it is the condition that failed
		return nil, ErrInvalidStage
	}
	return c, nil
}
