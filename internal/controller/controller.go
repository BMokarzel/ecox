package controller

import (
	"encoding/json"
	"errors"
	"net/http"

	"ecox/internal/job"
	"ecox/internal/middleware"
	"ecox/internal/service"
	"ecox/pkg/apperror"
	"ecox/pkg/logger"
	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"
)

type Controller struct {
	nodeService   service.NodeService
	systemService service.SystemService
	userService   service.UserService
	authService   service.AuthService
	dispatcher    job.Dispatcher
	log           logger.Logger
}

func New(
	nodeService service.NodeService,
	systemService service.SystemService,
	userService service.UserService,
	authService service.AuthService,
	jwtSecret string,
	dispatcher job.Dispatcher,
	log logger.Logger,
) http.Handler {
	c := &Controller{
		nodeService:   nodeService,
		systemService: systemService,
		userService:   userService,
		authService:   authService,
		dispatcher:    dispatcher,
		log:           log,
	}

	r := chi.NewRouter()
	r.Use(chiMiddleware.Logger)
	r.Use(chiMiddleware.Recoverer)

	r.Route("/nodes", func(r chi.Router) {
		r.Get("/", c.GetNodesBySystem)
		r.Post("/", c.CreateNode)
		r.Post("/extract", c.ExtractNode)
		r.Get("/{id}", c.GetNodeByID)
		r.Put("/{id}", c.UpdateNode)
		r.Delete("/{id}", c.DeleteNode)
	})

	r.Route("/systems", func(r chi.Router) {
		r.Get("/", c.GetSystemsByType)
		r.Post("/", c.CreateSystem)
		r.Get("/{id}", c.GetSystemByID)
		r.Put("/{id}", c.UpdateSystem)
		r.Delete("/{id}", c.DeleteSystem)
	})

	// Public auth endpoints
	r.Route("/auth", func(r chi.Router) {
		r.Post("/password", c.SetPassword)
		r.Post("/login", c.Login)
	})

	// Protected user endpoints
	r.Route("/users", func(r chi.Router) {
		r.Use(middleware.Auth(jwtSecret))
		r.Post("/", c.CreateUser)
		r.Get("/{id}", c.GetUserByID)
		r.Put("/{id}", c.UpdateUser)
	})

	return r
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func (c *Controller) writeError(w http.ResponseWriter, err error) {
	code := http.StatusInternalServerError
	var ae apperror.AppError
	if errors.As(err, &ae) {
		code = ae.Code()
	}
	if code >= 500 {
		c.log.Error("internal error", "err", err)
	} else {
		c.log.Warn("request error", "code", code, "err", err)
	}
	writeJSON(w, code, map[string]string{"error": err.Error()})
}
