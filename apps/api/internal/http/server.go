package http

import (
	"errors"
	"log/slog"
	"net/http"

	"barbersaas/apps/api/internal/config"
	apperrors "barbersaas/apps/api/internal/platform/errors"
	appmw "barbersaas/apps/api/internal/platform/middleware"
	"barbersaas/apps/api/internal/repository/postgres"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func NewServer(cfg config.Config, db *pgxpool.Pool, logger *slog.Logger) *echo.Echo {
	e := echo.New()
	e.HideBanner = true
	e.HTTPErrorHandler = errorHandler(logger)
	e.Use(appmw.RequestID)
	e.Use(middleware.Recover())
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: cfg.CORSOrigins,
		AllowMethods: []string{http.MethodGet, http.MethodPost, http.MethodPatch, http.MethodDelete, http.MethodOptions},
		AllowHeaders: []string{echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAccept, echo.HeaderAuthorization},
	}))

	repo := postgres.New(db)
	h := NewHandlers(repo, logger)

	e.GET("/health", h.Health)

	v1 := e.Group("/v1")
	v1.POST("/companies", h.CreateCompany)
	v1.GET("/companies", h.ListCompanies)
	v1.GET("/companies/:id", h.GetCompany)
	v1.POST("/branches", h.CreateBranch)
	v1.GET("/branches", h.ListBranches)
	v1.POST("/professionals", h.CreateProfessional)
	v1.GET("/professionals", h.ListProfessionals)
	v1.PATCH("/professionals/:id/active", h.SetProfessionalActive)
	v1.POST("/services", h.CreateService)
	v1.GET("/services", h.ListServices)
	v1.PATCH("/services/:id/active", h.SetServiceActive)
	v1.POST("/professional-services", h.AssignServiceToProfessional)
	v1.GET("/customers", h.ListCustomers)
	v1.POST("/appointments", h.CreateAppointment)
	v1.GET("/appointments", h.ListAppointments)
	v1.POST("/appointments/:id/cancel", h.CancelAppointment)
	v1.POST("/appointments/:id/reschedule", h.RescheduleAppointment)
	v1.GET("/availability", h.GetAvailability)
	v1.POST("/webhooks/whatsapp/:provider", h.WhatsAppWebhook)

	return e
}

func errorHandler(logger *slog.Logger) echo.HTTPErrorHandler {
	return func(err error, c echo.Context) {
		if c.Response().Committed {
			return
		}
		status := http.StatusInternalServerError
		body := apperrors.Internal("erro interno")

		var appErr *apperrors.AppError
		if errors.As(err, &appErr) {
			status = appErr.Status
			body = appErr
		} else if errors.Is(err, pgx.ErrNoRows) {
			status = http.StatusNotFound
			body = apperrors.NotFound("registro nao encontrado")
		} else if he, ok := err.(*echo.HTTPError); ok {
			status = he.Code
			body = &apperrors.AppError{Code: "http_error", Message: "requisicao invalida", Status: he.Code}
		} else {
			logger.Error("request failed", "error", err, "path", c.Request().URL.Path)
		}
		_ = c.JSON(status, body)
	}
}
