package postgres

import (
	"context"
	"encoding/json"
	"time"

	"barbersaas/apps/api/internal/domain/availability"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	db *pgxpool.Pool
}

func New(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

type Company struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Slug      string    `json:"slug"`
	Document  *string   `json:"document,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Branch struct {
	ID        string    `json:"id"`
	CompanyID string    `json:"company_id"`
	Name      string    `json:"name"`
	Phone     string    `json:"phone"`
	Address   *string   `json:"address,omitempty"`
	Timezone  string    `json:"timezone"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Professional struct {
	ID        string    `json:"id"`
	CompanyID string    `json:"company_id"`
	BranchID  string    `json:"branch_id"`
	Name      string    `json:"name"`
	Phone     *string   `json:"phone,omitempty"`
	Email     *string   `json:"email,omitempty"`
	Active    bool      `json:"active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Service struct {
	ID              string    `json:"id"`
	CompanyID       string    `json:"company_id"`
	BranchID        string    `json:"branch_id"`
	Name            string    `json:"name"`
	Description     *string   `json:"description,omitempty"`
	DurationMinutes int       `json:"duration_minutes"`
	PriceCents      *int      `json:"price_cents,omitempty"`
	Active          bool      `json:"active"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type Customer struct {
	ID        string    `json:"id"`
	CompanyID string    `json:"company_id"`
	Name      *string   `json:"name,omitempty"`
	Phone     string    `json:"phone"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Appointment struct {
	ID             string    `json:"id"`
	CompanyID      string    `json:"company_id"`
	BranchID       string    `json:"branch_id"`
	CustomerID     string    `json:"customer_id"`
	ProfessionalID string    `json:"professional_id"`
	ServiceID      string    `json:"service_id"`
	StartsAt       time.Time `json:"starts_at"`
	EndsAt         time.Time `json:"ends_at"`
	Status         string    `json:"status"`
	Source         string    `json:"source"`
	Notes          *string   `json:"notes,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func (r *Repository) CreateCompany(ctx context.Context, name, slug string, document *string) (Company, error) {
	row := r.db.QueryRow(ctx, `INSERT INTO companies (name, slug, document) VALUES ($1,$2,$3) RETURNING id,name,slug,document,created_at,updated_at`, name, slug, document)
	return scanCompany(row)
}

func (r *Repository) ListCompanies(ctx context.Context) ([]Company, error) {
	rows, err := r.db.Query(ctx, `SELECT id,name,slug,document,created_at,updated_at FROM companies ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Company
	for rows.Next() {
		item, err := scanCompany(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func (r *Repository) GetCompany(ctx context.Context, id string) (Company, error) {
	return scanCompany(r.db.QueryRow(ctx, `SELECT id,name,slug,document,created_at,updated_at FROM companies WHERE id=$1`, id))
}

func (r *Repository) CreateBranch(ctx context.Context, companyID, name, phone string, address *string, timezone string) (Branch, error) {
	row := r.db.QueryRow(ctx, `INSERT INTO branches (company_id,name,phone,address,timezone) VALUES ($1,$2,$3,$4,$5) RETURNING id,company_id,name,phone,address,timezone,created_at,updated_at`, companyID, name, phone, address, timezone)
	return scanBranch(row)
}

func (r *Repository) ListBranches(ctx context.Context, companyID string) ([]Branch, error) {
	rows, err := r.db.Query(ctx, `SELECT id,company_id,name,phone,address,timezone,created_at,updated_at FROM branches WHERE company_id=$1 ORDER BY name`, companyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Branch
	for rows.Next() {
		item, err := scanBranch(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func (r *Repository) CreateProfessional(ctx context.Context, p Professional) (Professional, error) {
	row := r.db.QueryRow(ctx, `INSERT INTO professionals (company_id,branch_id,name,phone,email,active) VALUES ($1,$2,$3,$4,$5,true) RETURNING id,company_id,branch_id,name,phone,email,active,created_at,updated_at`, p.CompanyID, p.BranchID, p.Name, p.Phone, p.Email)
	return scanProfessional(row)
}

func (r *Repository) ListProfessionals(ctx context.Context, companyID, branchID string) ([]Professional, error) {
	query := `SELECT id,company_id,branch_id,name,phone,email,active,created_at,updated_at FROM professionals WHERE company_id=$1 ORDER BY name`
	args := []any{companyID}
	if branchID != "" {
		query = `SELECT id,company_id,branch_id,name,phone,email,active,created_at,updated_at FROM professionals WHERE company_id=$1 AND branch_id=$2 ORDER BY name`
		args = append(args, branchID)
	}
	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Professional
	for rows.Next() {
		item, err := scanProfessional(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func (r *Repository) SetProfessionalActive(ctx context.Context, id string, active bool) (Professional, error) {
	row := r.db.QueryRow(ctx, `UPDATE professionals SET active=$2, updated_at=now() WHERE id=$1 RETURNING id,company_id,branch_id,name,phone,email,active,created_at,updated_at`, id, active)
	return scanProfessional(row)
}

func (r *Repository) CreateService(ctx context.Context, s Service) (Service, error) {
	row := r.db.QueryRow(ctx, `INSERT INTO services (company_id,branch_id,name,description,duration_minutes,price_cents,active) VALUES ($1,$2,$3,$4,$5,$6,true) RETURNING id,company_id,branch_id,name,description,duration_minutes,price_cents,active,created_at,updated_at`, s.CompanyID, s.BranchID, s.Name, s.Description, s.DurationMinutes, s.PriceCents)
	return scanService(row)
}

func (r *Repository) ListServices(ctx context.Context, companyID, branchID string) ([]Service, error) {
	query := `SELECT id,company_id,branch_id,name,description,duration_minutes,price_cents,active,created_at,updated_at FROM services WHERE company_id=$1 ORDER BY name`
	args := []any{companyID}
	if branchID != "" {
		query = `SELECT id,company_id,branch_id,name,description,duration_minutes,price_cents,active,created_at,updated_at FROM services WHERE company_id=$1 AND branch_id=$2 ORDER BY name`
		args = append(args, branchID)
	}
	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Service
	for rows.Next() {
		item, err := scanService(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func (r *Repository) SetServiceActive(ctx context.Context, id string, active bool) (Service, error) {
	row := r.db.QueryRow(ctx, `UPDATE services SET active=$2, updated_at=now() WHERE id=$1 RETURNING id,company_id,branch_id,name,description,duration_minutes,price_cents,active,created_at,updated_at`, id, active)
	return scanService(row)
}

func (r *Repository) AssignServiceToProfessional(ctx context.Context, professionalID, serviceID string) error {
	_, err := r.db.Exec(ctx, `INSERT INTO professional_services (professional_id, service_id) VALUES ($1,$2) ON CONFLICT DO NOTHING`, professionalID, serviceID)
	return err
}

func (r *Repository) UpsertCustomer(ctx context.Context, companyID, phone string, name *string) (Customer, error) {
	row := r.db.QueryRow(ctx, `INSERT INTO customers (company_id, phone, name) VALUES ($1,$2,$3)
		ON CONFLICT (company_id, phone) DO UPDATE SET name=COALESCE(EXCLUDED.name, customers.name), updated_at=now()
		RETURNING id,company_id,name,phone,created_at,updated_at`, companyID, phone, name)
	return scanCustomer(row)
}

func (r *Repository) ListCustomers(ctx context.Context, companyID string) ([]Customer, error) {
	rows, err := r.db.Query(ctx, `SELECT id,company_id,name,phone,created_at,updated_at FROM customers WHERE company_id=$1 ORDER BY updated_at DESC`, companyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Customer
	for rows.Next() {
		item, err := scanCustomer(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func (r *Repository) CreateAppointment(ctx context.Context, a Appointment) (Appointment, error) {
	if a.Status == "" {
		a.Status = "confirmed"
	}
	if a.Source == "" {
		a.Source = "manual"
	}
	row := r.db.QueryRow(ctx, `INSERT INTO appointments (company_id,branch_id,customer_id,professional_id,service_id,starts_at,ends_at,status,source,notes)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
		RETURNING id,company_id,branch_id,customer_id,professional_id,service_id,starts_at,ends_at,status,source,notes,created_at,updated_at`,
		a.CompanyID, a.BranchID, a.CustomerID, a.ProfessionalID, a.ServiceID, a.StartsAt, a.EndsAt, a.Status, a.Source, a.Notes)
	return scanAppointment(row)
}

func (r *Repository) ListAppointments(ctx context.Context, companyID, branchID string, date time.Time) ([]Appointment, error) {
	start := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, date.Location())
	end := start.Add(24 * time.Hour)
	rows, err := r.db.Query(ctx, `SELECT id,company_id,branch_id,customer_id,professional_id,service_id,starts_at,ends_at,status,source,notes,created_at,updated_at FROM appointments WHERE company_id=$1 AND branch_id=$2 AND starts_at >= $3 AND starts_at < $4 ORDER BY starts_at`, companyID, branchID, start, end)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Appointment
	for rows.Next() {
		item, err := scanAppointment(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func (r *Repository) CancelAppointment(ctx context.Context, id string) (Appointment, error) {
	row := r.db.QueryRow(ctx, `UPDATE appointments SET status='cancelled', updated_at=now() WHERE id=$1 RETURNING id,company_id,branch_id,customer_id,professional_id,service_id,starts_at,ends_at,status,source,notes,created_at,updated_at`, id)
	return scanAppointment(row)
}

func (r *Repository) RescheduleAppointment(ctx context.Context, id string, startsAt, endsAt time.Time) (Appointment, error) {
	row := r.db.QueryRow(ctx, `UPDATE appointments SET starts_at=$2, ends_at=$3, updated_at=now() WHERE id=$1 RETURNING id,company_id,branch_id,customer_id,professional_id,service_id,starts_at,ends_at,status,source,notes,created_at,updated_at`, id, startsAt, endsAt)
	return scanAppointment(row)
}

func (r *Repository) GetServiceInfo(ctx context.Context, serviceID string) (availability.ServiceInfo, error) {
	var info availability.ServiceInfo
	err := r.db.QueryRow(ctx, `SELECT duration_minutes FROM services WHERE id=$1`, serviceID).Scan(&info.DurationMinutes)
	return info, err
}

func (r *Repository) ListWorkingHours(ctx context.Context, companyID, branchID, professionalID string, weekday int) ([]availability.WorkingHour, error) {
	query := `SELECT weekday, starts_at::text, ends_at::text, active FROM working_hours WHERE company_id=$1 AND branch_id=$2 AND professional_id IS NULL AND weekday=$3 AND active=true ORDER BY professional_id NULLS LAST`
	args := []any{companyID, branchID, weekday}
	if professionalID != "" {
		query = `SELECT weekday, starts_at::text, ends_at::text, active FROM working_hours WHERE company_id=$1 AND branch_id=$2 AND (professional_id=$3 OR professional_id IS NULL) AND weekday=$4 AND active=true ORDER BY professional_id NULLS LAST`
		args = []any{companyID, branchID, professionalID, weekday}
	}
	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []availability.WorkingHour
	for rows.Next() {
		var item availability.WorkingHour
		if err := rows.Scan(&item.Weekday, &item.StartsAt, &item.EndsAt, &item.Active); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func (r *Repository) ListBusyIntervals(ctx context.Context, companyID, branchID, professionalID string, day time.Time) ([]availability.BusyInterval, error) {
	start := time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, day.Location())
	end := start.Add(24 * time.Hour)
	query := `SELECT starts_at, ends_at FROM schedule_blocks WHERE company_id=$1 AND branch_id=$2 AND professional_id IS NULL AND starts_at < $4 AND ends_at > $3`
	args := []any{companyID, branchID, start, end}
	if professionalID != "" {
		query = `SELECT starts_at, ends_at FROM appointments WHERE company_id=$1 AND branch_id=$2 AND professional_id=$3 AND status IN ('pending','confirmed') AND starts_at < $5 AND ends_at > $4
		UNION ALL
		SELECT starts_at, ends_at FROM schedule_blocks WHERE company_id=$1 AND branch_id=$2 AND (professional_id=$3 OR professional_id IS NULL) AND starts_at < $5 AND ends_at > $4`
		args = []any{companyID, branchID, professionalID, start, end}
	}
	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []availability.BusyInterval
	for rows.Next() {
		var item availability.BusyInterval
		if err := rows.Scan(&item.StartsAt, &item.EndsAt); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func (r *Repository) FindConnectionByInstance(ctx context.Context, provider, instance string) (companyID, branchID string, err error) {
	err = r.db.QueryRow(ctx, `SELECT company_id, branch_id FROM whatsapp_connections WHERE provider=$1 AND instance_name=$2`, provider, instance).Scan(&companyID, &branchID)
	return companyID, branchID, err
}

func (r *Repository) UpsertConversationSession(ctx context.Context, companyID, branchID, customerID, phone string) (string, map[string]any, error) {
	var id string
	var raw []byte
	err := r.db.QueryRow(ctx, `INSERT INTO conversation_sessions (company_id,branch_id,customer_id,phone,last_message_at)
		VALUES ($1,$2,$3,$4,now())
		ON CONFLICT (company_id, branch_id, phone) DO UPDATE SET customer_id=EXCLUDED.customer_id, last_message_at=now(), updated_at=now()
		RETURNING id, context`, companyID, branchID, customerID, phone).Scan(&id, &raw)
	if err != nil {
		return "", nil, err
	}
	ctxMap := map[string]any{}
	_ = json.Unmarshal(raw, &ctxMap)
	return id, ctxMap, nil
}

func (r *Repository) SaveMessage(ctx context.Context, companyID, branchID, sessionID, direction, phone, content, messageType, providerMessageID string, metadata any) error {
	raw, _ := json.Marshal(metadata)
	_, err := r.db.Exec(ctx, `INSERT INTO messages (company_id,branch_id,conversation_session_id,direction,phone,content,message_type,provider_message_id,metadata) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`, companyID, branchID, sessionID, direction, phone, content, messageType, providerMessageID, raw)
	return err
}

func (r *Repository) SaveAIToolCall(ctx context.Context, companyID, sessionID, tool string, input, output any, status string, errText *string) error {
	inRaw, _ := json.Marshal(input)
	outRaw, _ := json.Marshal(output)
	_, err := r.db.Exec(ctx, `INSERT INTO ai_tool_calls (company_id,conversation_session_id,tool_name,input,output,status,error) VALUES ($1,$2,$3,$4,$5,$6,$7)`, companyID, sessionID, tool, inRaw, outRaw, status, errText)
	return err
}

func scanCompany(row pgx.Row) (Company, error) {
	var item Company
	err := row.Scan(&item.ID, &item.Name, &item.Slug, &item.Document, &item.CreatedAt, &item.UpdatedAt)
	return item, err
}

func scanBranch(row pgx.Row) (Branch, error) {
	var item Branch
	err := row.Scan(&item.ID, &item.CompanyID, &item.Name, &item.Phone, &item.Address, &item.Timezone, &item.CreatedAt, &item.UpdatedAt)
	return item, err
}

func scanProfessional(row pgx.Row) (Professional, error) {
	var item Professional
	err := row.Scan(&item.ID, &item.CompanyID, &item.BranchID, &item.Name, &item.Phone, &item.Email, &item.Active, &item.CreatedAt, &item.UpdatedAt)
	return item, err
}

func scanService(row pgx.Row) (Service, error) {
	var item Service
	err := row.Scan(&item.ID, &item.CompanyID, &item.BranchID, &item.Name, &item.Description, &item.DurationMinutes, &item.PriceCents, &item.Active, &item.CreatedAt, &item.UpdatedAt)
	return item, err
}

func scanCustomer(row pgx.Row) (Customer, error) {
	var item Customer
	err := row.Scan(&item.ID, &item.CompanyID, &item.Name, &item.Phone, &item.CreatedAt, &item.UpdatedAt)
	return item, err
}

func scanAppointment(row pgx.Row) (Appointment, error) {
	var item Appointment
	err := row.Scan(&item.ID, &item.CompanyID, &item.BranchID, &item.CustomerID, &item.ProfessionalID, &item.ServiceID, &item.StartsAt, &item.EndsAt, &item.Status, &item.Source, &item.Notes, &item.CreatedAt, &item.UpdatedAt)
	return item, err
}
