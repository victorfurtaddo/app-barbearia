package http

import (
	"io"
	"log/slog"
	"net/http"
	"time"

	"barbersaas/apps/api/internal/domain/ai"
	"barbersaas/apps/api/internal/domain/availability"
	"barbersaas/apps/api/internal/domain/whatsapp"
	apperrors "barbersaas/apps/api/internal/platform/errors"
	"barbersaas/apps/api/internal/repository/postgres"

	"github.com/labstack/echo/v4"
)

type Handlers struct {
	repo         *postgres.Repository
	availability *availability.Service
	interpreter  ai.Interpreter
	logger       *slog.Logger
}

func NewHandlers(repo *postgres.Repository, logger *slog.Logger) *Handlers {
	return &Handlers{
		repo:         repo,
		availability: availability.NewService(repo),
		interpreter:  ai.NewRuleBasedInterpreter(),
		logger:       logger,
	}
}

func (h *Handlers) Health(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handlers) CreateCompany(c echo.Context) error {
	var req struct {
		Name     string  `json:"name"`
		Slug     string  `json:"slug"`
		Document *string `json:"document"`
	}
	if err := c.Bind(&req); err != nil {
		return err
	}
	if req.Name == "" || req.Slug == "" {
		return apperrors.BadRequest("name e slug sao obrigatorios")
	}
	item, err := h.repo.CreateCompany(c.Request().Context(), req.Name, req.Slug, req.Document)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, item)
}

func (h *Handlers) ListCompanies(c echo.Context) error {
	items, err := h.repo.ListCompanies(c.Request().Context())
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, items)
}

func (h *Handlers) GetCompany(c echo.Context) error {
	item, err := h.repo.GetCompany(c.Request().Context(), c.Param("id"))
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, item)
}

func (h *Handlers) CreateBranch(c echo.Context) error {
	var req struct {
		CompanyID string  `json:"company_id"`
		Name      string  `json:"name"`
		Phone     string  `json:"phone"`
		Address   *string `json:"address"`
		Timezone  string  `json:"timezone"`
	}
	if err := c.Bind(&req); err != nil {
		return err
	}
	if req.Timezone == "" {
		req.Timezone = "America/Sao_Paulo"
	}
	item, err := h.repo.CreateBranch(c.Request().Context(), req.CompanyID, req.Name, req.Phone, req.Address, req.Timezone)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, item)
}

func (h *Handlers) ListBranches(c echo.Context) error {
	items, err := h.repo.ListBranches(c.Request().Context(), c.QueryParam("company_id"))
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, items)
}

func (h *Handlers) CreateProfessional(c echo.Context) error {
	var req postgres.Professional
	if err := c.Bind(&req); err != nil {
		return err
	}
	item, err := h.repo.CreateProfessional(c.Request().Context(), req)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, item)
}

func (h *Handlers) ListProfessionals(c echo.Context) error {
	items, err := h.repo.ListProfessionals(c.Request().Context(), c.QueryParam("company_id"), c.QueryParam("branch_id"))
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, items)
}

func (h *Handlers) SetProfessionalActive(c echo.Context) error {
	var req struct {
		Active bool `json:"active"`
	}
	if err := c.Bind(&req); err != nil {
		return err
	}
	item, err := h.repo.SetProfessionalActive(c.Request().Context(), c.Param("id"), req.Active)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, item)
}

func (h *Handlers) CreateService(c echo.Context) error {
	var req postgres.Service
	if err := c.Bind(&req); err != nil {
		return err
	}
	item, err := h.repo.CreateService(c.Request().Context(), req)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, item)
}

func (h *Handlers) ListServices(c echo.Context) error {
	items, err := h.repo.ListServices(c.Request().Context(), c.QueryParam("company_id"), c.QueryParam("branch_id"))
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, items)
}

func (h *Handlers) SetServiceActive(c echo.Context) error {
	var req struct {
		Active bool `json:"active"`
	}
	if err := c.Bind(&req); err != nil {
		return err
	}
	item, err := h.repo.SetServiceActive(c.Request().Context(), c.Param("id"), req.Active)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, item)
}

func (h *Handlers) AssignServiceToProfessional(c echo.Context) error {
	var req struct {
		ProfessionalID string `json:"professional_id"`
		ServiceID      string `json:"service_id"`
	}
	if err := c.Bind(&req); err != nil {
		return err
	}
	if err := h.repo.AssignServiceToProfessional(c.Request().Context(), req.ProfessionalID, req.ServiceID); err != nil {
		return err
	}
	return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handlers) ListCustomers(c echo.Context) error {
	items, err := h.repo.ListCustomers(c.Request().Context(), c.QueryParam("company_id"))
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, items)
}

func (h *Handlers) CreateAppointment(c echo.Context) error {
	var req postgres.Appointment
	if err := c.Bind(&req); err != nil {
		return err
	}
	item, err := h.repo.CreateAppointment(c.Request().Context(), req)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, item)
}

func (h *Handlers) ListAppointments(c echo.Context) error {
	date, err := parseDate(c.QueryParam("date"))
	if err != nil {
		return apperrors.BadRequest("date deve estar no formato YYYY-MM-DD")
	}
	items, err := h.repo.ListAppointments(c.Request().Context(), c.QueryParam("company_id"), c.QueryParam("branch_id"), date)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, items)
}

func (h *Handlers) CancelAppointment(c echo.Context) error {
	item, err := h.repo.CancelAppointment(c.Request().Context(), c.Param("id"))
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, item)
}

func (h *Handlers) RescheduleAppointment(c echo.Context) error {
	var req struct {
		StartsAt time.Time `json:"starts_at"`
		EndsAt   time.Time `json:"ends_at"`
	}
	if err := c.Bind(&req); err != nil {
		return err
	}
	item, err := h.repo.RescheduleAppointment(c.Request().Context(), c.Param("id"), req.StartsAt, req.EndsAt)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, item)
}

func (h *Handlers) GetAvailability(c echo.Context) error {
	date, err := parseDate(c.QueryParam("date"))
	if err != nil {
		return apperrors.BadRequest("date deve estar no formato YYYY-MM-DD")
	}
	slots, err := h.availability.AvailableSlots(c.Request().Context(), availability.Query{
		CompanyID:      c.QueryParam("company_id"),
		BranchID:       c.QueryParam("branch_id"),
		ProfessionalID: c.QueryParam("professional_id"),
		ServiceID:      c.QueryParam("service_id"),
		Date:           date,
	})
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, map[string]any{"slots": slots})
}

func (h *Handlers) WhatsAppWebhook(c echo.Context) error {
	body, err := io.ReadAll(c.Request().Body)
	if err != nil {
		return err
	}
	req, err := whatsapp.NormalizeIncomingMessage(c.Param("provider"), body)
	if err != nil {
		return apperrors.BadRequest(err.Error())
	}
	if req.FromMe {
		return c.JSON(http.StatusOK, map[string]any{"status": "ignored", "reason": "message_from_own_number"})
	}

	ctx := c.Request().Context()
	companyID, branchID, err := h.repo.FindConnectionByInstance(ctx, c.Param("provider"), req.Instance)
	if err != nil {
		return err
	}
	customer, err := h.repo.UpsertCustomer(ctx, companyID, req.Phone, optionalString(req.Name))
	if err != nil {
		return err
	}
	sessionID, sessionContext, err := h.repo.UpsertConversationSession(ctx, companyID, branchID, customer.ID, req.Phone)
	if err != nil {
		return err
	}
	if err := h.repo.SaveMessage(ctx, companyID, branchID, sessionID, "inbound", req.Phone, req.Message, req.MessageType, req.ProviderMessageID, map[string]any{"provider": c.Param("provider")}); err != nil {
		return err
	}

	result, err := h.interpreter.InterpretAppointmentMessage(ctx, ai.AppointmentInterpretationInput{
		CompanyID: companyID, BranchID: branchID, Phone: req.Phone, Name: req.Name, Message: req.Message, Context: sessionContext,
	})
	if err != nil {
		return err
	}
	_ = h.repo.SaveAIToolCall(ctx, companyID, sessionID, "interpret_appointment_message", req, result, "succeeded", nil)

	reply := result.Reply
	if result.Intent == ai.IntentCheckAvailability {
		reply = "Encontrei sua intencao de agendamento. Para confirmar, envie o horario exato desejado ou consulte a agenda no dashboard."
	}
	if err := h.repo.SaveMessage(ctx, companyID, branchID, sessionID, "outbound", req.Phone, reply, "text", "", map[string]any{"intent": result.Intent}); err != nil {
		return err
	}

	return c.JSON(http.StatusOK, map[string]any{
		"company_id": companyID,
		"branch_id":  branchID,
		"customer":   customer,
		"intent":     result,
		"reply":      reply,
	})
}

func parseDate(value string) (time.Time, error) {
	if value == "" {
		return time.Now(), nil
	}
	return time.Parse("2006-01-02", value)
}

func optionalString(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}
