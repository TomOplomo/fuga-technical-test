package server

import (
	"net/http"

	"fuga-backend/internal/auth"
	"fuga-backend/internal/config"
	handler "fuga-backend/internal/handler/http"
	"fuga-backend/internal/middleware"
	"fuga-backend/internal/models"
	"fuga-backend/internal/repository"
	"fuga-backend/internal/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const (
	// maxBodyBytes is the default largest request body (1 MB): a bigger JSON
	// body is refused instead of being loaded in memory.
	maxBodyBytes = 1 << 20
	// maxUploadBytes is the limit of routes that receive a CV (5 MB file + form fields).
	maxUploadBytes = 6 << 20
	// maxAudioUploadBytes is the limit of the report route (14 MB audio + notes).
	maxAudioUploadBytes = 16 << 20
)

// limitBody refuses request bodies bigger than n bytes. It is set per group,
// not globally, because a MaxBytesReader cannot be raised once installed.
func limitBody(n int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, n)
		c.Next()
	}
}

// Dependencies groups what the router needs. Add your own services here.
type Dependencies struct {
	Config    *config.Config
	DB        *gorm.DB
	Tokens    *auth.TokenManager
	Users     *repository.UserRepository
	Auth      *services.AuthService
	User      *services.UserService
	Candidate *services.CandidateService
}

// NewRouter builds the Gin engine with its middlewares and routes.
func NewRouter(d Dependencies) (*gin.Engine, error) {
	if d.Config.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	r.Use(middleware.RequestLogger(), gin.Recovery())

	// No proxy is trusted: the logged client IP is the TCP peer address.
	if err := r.SetTrustedProxies(nil); err != nil {
		return nil, err
	}

	r.Use(middleware.CORS(d.Config.AllowedOrigins))

	authHandler := handler.NewAuthHandler(d.Auth)
	userHandler := handler.NewUserHandler(d.User)
	candidateHandler := handler.NewCandidateHandler(d.Candidate)
	healthHandler := handler.NewHealthHandler(d.DB)

	r.GET("/health", limitBody(maxBodyBytes), healthHandler.Health)
	// Uptime monitors (UptimeRobot) probe with HEAD; Gin does not map HEAD to GET.
	r.HEAD("/health", limitBody(maxBodyBytes), healthHandler.Health)

	api := r.Group("/api/v1", limitBody(maxBodyBytes))
	api.POST("/auth/login", authHandler.Login)

	// LOGGED IN (any role). Restrict a group to one role by chaining
	// middleware.RequireRole(d.Users, models.RoleHR) after AuthMiddleware.
	protected := api.Group("")
	protected.Use(middleware.AuthMiddleware(d.Tokens))
	{
		protected.GET("/users/me", userHandler.GetMe)

		hrOrManager := protected.Group("", middleware.RequireRole(d.Users, models.RoleHR, models.RoleManager))
		hrOrManager.GET("/candidates", candidateHandler.List)
		hrOrManager.GET("/candidates/:id", candidateHandler.Get)
		hrOrManager.GET("/candidates/:id/cv", candidateHandler.GetCV)
		hrOrManager.PUT("/candidates/:id/interview", candidateHandler.ScheduleInterview)

		managerOnly := protected.Group("", middleware.RequireRole(d.Users, models.RoleManager))
		managerOnly.PUT("/candidates/:id/report", candidateHandler.ValidateReport)
		managerOnly.PUT("/candidates/:id/trial", candidateHandler.ScheduleTrial)
		managerOnly.PUT("/candidates/:id/debrief", candidateHandler.Debrief)

		hrOnly := protected.Group("", middleware.RequireRole(d.Users, models.RoleHR))
		hrOnly.DELETE("/candidates/:id", candidateHandler.Delete)
		hrOnly.PUT("/candidates/:id/validation", candidateHandler.Validate)
		hrOnly.GET("/candidates/:id/payfit", candidateHandler.Payfit)
	}

	// CV uploads: same auth, bigger body limit (the group-level 1 MB reader of
	// api is replaced by registering these routes on a separate group).
	uploads := r.Group("/api/v1", limitBody(maxUploadBytes))
	uploads.Use(middleware.AuthMiddleware(d.Tokens), middleware.RequireRole(d.Users, models.RoleHR))
	{
		uploads.POST("/candidates", candidateHandler.Create)
		uploads.PATCH("/candidates/:id", candidateHandler.Update)
	}

	// Interview recordings: same idea, with their own limit.
	recordings := r.Group("/api/v1", limitBody(maxAudioUploadBytes))
	recordings.Use(middleware.AuthMiddleware(d.Tokens), middleware.RequireRole(d.Users, models.RoleManager))
	recordings.POST("/candidates/:id/report", candidateHandler.GenerateReport)

	return r, nil
}
