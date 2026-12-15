package server

import (
	"net/http"

	"fuga-backend/internal/auth"
	"fuga-backend/internal/config"
	handler "fuga-backend/internal/handler/http"
	"fuga-backend/internal/middleware"
	"fuga-backend/internal/repository"
	"fuga-backend/internal/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// maxBodyBytes is the largest request body accepted (1 MB): a bigger JSON body
// is refused instead of being loaded in memory.
const maxBodyBytes = 1 << 20

// Dependencies groups what the router needs. Add your own services here.
type Dependencies struct {
	Config *config.Config
	DB     *gorm.DB
	Tokens *auth.TokenManager
	Users  *repository.UserRepository
	Auth   *services.AuthService
	User   *services.UserService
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
	r.Use(func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBodyBytes)
		c.Next()
	})

	authHandler := handler.NewAuthHandler(d.Auth)
	userHandler := handler.NewUserHandler(d.User)
	healthHandler := handler.NewHealthHandler(d.DB)

	r.GET("/health", healthHandler.Health)

	api := r.Group("/api/v1")
	api.POST("/auth/login", authHandler.Login)

	// LOGGED IN (any role). Restrict a group to one role by chaining
	// middleware.RequireRole(d.Users, models.RoleHR) after AuthMiddleware.
	protected := api.Group("")
	protected.Use(middleware.AuthMiddleware(d.Tokens))
	{
		protected.GET("/users/me", userHandler.GetMe)
	}

	return r, nil
}
