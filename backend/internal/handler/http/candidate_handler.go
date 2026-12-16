package http

import (
	"errors"
	"io"
	"net/http"

	"fuga-backend/internal/ai"
	"fuga-backend/internal/middleware"
	"fuga-backend/internal/services"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
)

type CandidateHandler struct {
	candidates *services.CandidateService
}

func NewCandidateHandler(candidates *services.CandidateService) *CandidateHandler {
	return &CandidateHandler{candidates: candidates}
}

// Create answers POST /candidates (multipart/form-data).
func (h *CandidateHandler) Create(c *gin.Context) {
	userID, ok := middleware.UserIDFromContext(c)
	if !ok {
		respondError(c, http.StatusUnauthorized, "unauthorized", "")
		return
	}
	in, err := readCandidateForm(c)
	if err != nil {
		h.fail(c, err, "Create candidate failed")
		return
	}
	cand, err := h.candidates.Create(c.Request.Context(), userID, in)
	if err != nil {
		h.fail(c, err, "Create candidate failed")
		return
	}
	c.JSON(http.StatusCreated, toCandidateResponse(cand))
}

// List answers GET /candidates.
func (h *CandidateHandler) List(c *gin.Context) {
	list, err := h.candidates.List(c.Request.Context())
	if err != nil {
		h.fail(c, err, "List candidates failed")
		return
	}
	c.JSON(http.StatusOK, toCandidateResponses(list))
}

// Get answers GET /candidates/:id.
func (h *CandidateHandler) Get(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	cand, err := h.candidates.Get(c.Request.Context(), id)
	if err != nil {
		h.fail(c, err, "Get candidate failed")
		return
	}
	c.JSON(http.StatusOK, toCandidateResponse(cand))
}

// GetCV answers GET /candidates/:id/cv with the PDF.
func (h *CandidateHandler) GetCV(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	cand, err := h.candidates.GetCV(c.Request.Context(), id)
	if err != nil {
		h.fail(c, err, "Get candidate CV failed")
		return
	}
	// The filename was sanitized at upload (letters, digits, . _ - and space only).
	c.Header("Content-Disposition", `inline; filename="`+cand.CVFilename+`"`)
	c.Header("X-Content-Type-Options", "nosniff")
	c.Data(http.StatusOK, "application/pdf", cand.CV)
}

// Update answers PATCH /candidates/:id (multipart/form-data, all fields optional).
func (h *CandidateHandler) Update(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	in, err := readCandidateForm(c)
	if err != nil {
		h.fail(c, err, "Update candidate failed")
		return
	}
	cand, err := h.candidates.Update(c.Request.Context(), id, in)
	if err != nil {
		h.fail(c, err, "Update candidate failed")
		return
	}
	c.JSON(http.StatusOK, toCandidateResponse(cand))
}

// Delete answers DELETE /candidates/:id.
func (h *CandidateHandler) Delete(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	if err := h.candidates.Delete(c.Request.Context(), id); err != nil {
		h.fail(c, err, "Delete candidate failed")
		return
	}
	c.Status(http.StatusNoContent)
}

func parseID(c *gin.Context) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		respondError(c, http.StatusBadRequest, "invalid_id", "id must be a UUID")
		return uuid.Nil, false
	}
	return id, true
}

// readCandidateForm reads the multipart fields; a field that is not sent stays nil.
func readCandidateForm(c *gin.Context) (services.CandidateInput, error) {
	var in services.CandidateInput
	// 1 MB kept in memory, the rest goes to temp files.
	if err := c.Request.ParseMultipartForm(1 << 20); err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			return in, services.ErrCVTooLarge
		}
		return in, services.ErrInvalidBody
	}
	opt := func(key string) *string {
		if v, ok := c.GetPostForm(key); ok {
			return &v
		}
		return nil
	}
	in.FirstName, in.LastName = opt("first_name"), opt("last_name")
	in.Position, in.ContractType, in.Notes = opt("position"), opt("contract_type"), opt("notes")

	fh, err := c.FormFile("cv")
	if errors.Is(err, http.ErrMissingFile) {
		return in, nil
	}
	if err != nil {
		return in, services.ErrInvalidBody
	}
	if fh.Size > services.MaxCVBytes {
		return in, services.ErrCVTooLarge
	}
	f, err := fh.Open()
	if err != nil {
		return in, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, services.MaxCVBytes+1))
	if err != nil {
		return in, err
	}
	in.CV = &services.CVFile{Filename: fh.Filename, Data: data}
	return in, nil
}

// fail maps service errors to HTTP errors.
func (h *CandidateHandler) fail(c *gin.Context, err error, logMsg string) {
	switch {
	case errors.Is(err, services.ErrInvalidBody):
		respondError(c, http.StatusBadRequest, "invalid_body", err.Error())
	case errors.Is(err, services.ErrInvalidPosition):
		respondError(c, http.StatusBadRequest, "invalid_position", "position must be floor or kitchen")
	case errors.Is(err, services.ErrInvalidContractType):
		respondError(c, http.StatusBadRequest, "invalid_contract_type", "contract_type must be cdi, cdd or extra")
	case errors.Is(err, services.ErrMissingCV):
		respondError(c, http.StatusBadRequest, "missing_cv", "cv file is required")
	case errors.Is(err, services.ErrInvalidCV):
		respondError(c, http.StatusBadRequest, "invalid_cv", "cv must be a PDF file")
	case errors.Is(err, services.ErrCVTooLarge):
		respondError(c, http.StatusRequestEntityTooLarge, "cv_too_large", "cv must be 5 MB or less")
	case errors.Is(err, services.ErrCandidateNotFound):
		respondError(c, http.StatusNotFound, "candidate_not_found", "")
	case errors.Is(err, services.ErrContractLocked):
		respondError(c, http.StatusConflict, "contract_locked", "contract_type cannot change after the debrief")
	case errors.Is(err, services.ErrInvalidEmail):
		respondError(c, http.StatusBadRequest, "invalid_email", "email is not valid")
	case errors.Is(err, services.ErrInvalidPostalCode):
		respondError(c, http.StatusBadRequest, "invalid_postal_code", "postal_code must be 5 digits")
	case errors.Is(err, services.ErrInvalidSSN):
		respondError(c, http.StatusBadRequest, "invalid_ssn", "social_security_number must be 15 digits")
	case errors.Is(err, services.ErrInvalidHours):
		respondError(c, http.StatusBadRequest, "invalid_hours", "weekly_hours must be between 1 and 48")
	case errors.Is(err, services.ErrInvalidStage):
		respondError(c, http.StatusConflict, "invalid_stage", "not allowed at this stage of the candidate")
	case errors.Is(err, services.ErrInvalidDate):
		respondError(c, http.StatusBadRequest, "invalid_date", "invalid date: RFC3339 (in the future for a trial), or YYYY-MM-DD with end_date not before start_date")
	case errors.Is(err, services.ErrMissingInput):
		respondError(c, http.StatusBadRequest, "missing_input", "notes or audio is required")
	case errors.Is(err, services.ErrConsentRequired):
		respondError(c, http.StatusBadRequest, "consent_required", "consent must be true to send a recording")
	case errors.Is(err, services.ErrInvalidAudio):
		respondError(c, http.StatusBadRequest, "invalid_audio", "unsupported or empty audio file")
	case errors.Is(err, services.ErrAudioTooLarge):
		respondError(c, http.StatusRequestEntityTooLarge, "audio_too_large", "audio must be 14 MB or less")
	case errors.Is(err, ai.ErrNotConfigured):
		respondError(c, http.StatusServiceUnavailable, "ai_not_configured", "")
	case errors.Is(err, services.ErrAIFailed):
		log.Error().Err(err).Str("route", c.FullPath()).Msg(logMsg)
		respondError(c, http.StatusBadGateway, "ai_failed", "the report could not be generated, try again")
	default:
		respondInternal(c, err, logMsg)
	}
}
