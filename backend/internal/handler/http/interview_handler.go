package http

import (
	"errors"
	"io"
	"net/http"
	"time"

	"fuga-backend/internal/ai"
	"fuga-backend/internal/models"
	"fuga-backend/internal/services"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
)

const (
	// uploadTimeout leaves time to send a recording over a mobile network.
	uploadTimeout = 2 * time.Minute
	// reportTimeout covers the upload, the AI call and the answer.
	reportTimeout = uploadTimeout + ai.Timeout + 30*time.Second
)

// ScheduleInterview answers PUT /candidates/:id/interview.
func (h *CandidateHandler) ScheduleInterview(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var req InterviewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "invalid_body", "")
		return
	}
	at, err := time.Parse(time.RFC3339, req.InterviewAt)
	if err != nil {
		h.fail(c, services.ErrInvalidDate, "Schedule interview failed")
		return
	}
	cand, err := h.candidates.ScheduleInterview(c.Request.Context(), id, at)
	if err != nil {
		h.fail(c, err, "Schedule interview failed")
		return
	}
	c.JSON(http.StatusOK, toCandidateResponse(cand))
}

// GenerateReport answers POST /candidates/:id/report (multipart/form-data).
func (h *CandidateHandler) GenerateReport(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	// The server timeouts are too short for this route only.
	rc := http.NewResponseController(c.Writer)
	if err := errors.Join(
		rc.SetReadDeadline(time.Now().Add(uploadTimeout)),
		rc.SetWriteDeadline(time.Now().Add(reportTimeout)),
	); err != nil {
		log.Warn().Err(err).Msg("Could not extend the request deadlines")
	}

	in, err := readReportForm(c)
	if err != nil {
		h.fail(c, err, "Generate report failed")
		return
	}
	cand, err := h.candidates.GenerateReport(c.Request.Context(), id, in)
	if err != nil {
		h.fail(c, err, "Generate report failed")
		return
	}
	c.JSON(http.StatusOK, toCandidateResponse(cand))
}

// ValidateReport answers PUT /candidates/:id/report.
func (h *CandidateHandler) ValidateReport(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var req ai.Report
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "invalid_body", "")
		return
	}
	cand, err := h.candidates.ValidateReport(c.Request.Context(), id, req)
	if err != nil {
		h.fail(c, err, "Validate report failed")
		return
	}
	c.JSON(http.StatusOK, toCandidateResponse(cand))
}

// ScheduleTrial answers PUT /candidates/:id/trial.
func (h *CandidateHandler) ScheduleTrial(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var req TrialRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "invalid_body", "")
		return
	}
	at, err := time.Parse(time.RFC3339, req.TrialAt)
	if err != nil {
		h.fail(c, services.ErrInvalidDate, "Schedule trial failed")
		return
	}
	cand, err := h.candidates.ScheduleTrial(c.Request.Context(), id, at)
	if err != nil {
		h.fail(c, err, "Schedule trial failed")
		return
	}
	c.JSON(http.StatusOK, toCandidateResponse(cand))
}

// Debrief answers PUT /candidates/:id/debrief.
func (h *CandidateHandler) Debrief(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var req DebriefRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "invalid_body", "")
		return
	}
	cand, err := h.candidates.Debrief(c.Request.Context(), id, services.DebriefInput(req))
	if err != nil {
		h.fail(c, err, "Debrief failed")
		return
	}
	c.JSON(http.StatusOK, toCandidateResponse(cand))
}

// Validate answers PUT /candidates/:id/validation.
func (h *CandidateHandler) Validate(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var req ValidationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "invalid_body", "")
		return
	}
	cand, err := h.candidates.Validate(c.Request.Context(), id, models.Payroll(req))
	if err != nil {
		h.fail(c, err, "Validate candidate failed")
		return
	}
	c.JSON(http.StatusOK, toCandidateResponse(cand))
}

// Payfit answers GET /candidates/:id/payfit.
func (h *CandidateHandler) Payfit(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	cand, err := h.candidates.Validated(c.Request.Context(), id)
	if err != nil {
		h.fail(c, err, "Get PayFit file failed")
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, toPayfitResponse(cand))
}

func readReportForm(c *gin.Context) (services.ReportInput, error) {
	var in services.ReportInput
	// Everything stays in memory (the body is capped by the router): the
	// recording must never be written to disk, not even as a temp file.
	if err := c.Request.ParseMultipartForm(services.MaxAudioBytes + 2<<20); err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			return in, services.ErrAudioTooLarge
		}
		return in, services.ErrInvalidBody
	}
	in.Notes = c.PostForm("notes")
	in.Consent = c.PostForm("consent") == "true"

	fh, err := c.FormFile("audio")
	if errors.Is(err, http.ErrMissingFile) {
		return in, nil
	}
	if err != nil {
		return in, services.ErrInvalidBody
	}
	if fh.Size > services.MaxAudioBytes {
		return in, services.ErrAudioTooLarge
	}
	f, err := fh.Open()
	if err != nil {
		return in, err
	}
	defer f.Close()
	data, err := io.ReadAll(f)
	if err != nil {
		return in, err
	}
	in.Audio = &services.AudioFile{ContentType: fh.Header.Get("Content-Type"), Data: data}
	return in, nil
}
