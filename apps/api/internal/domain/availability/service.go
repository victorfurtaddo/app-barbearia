package availability

import (
	"context"
	"time"
)

type Slot struct {
	StartsAt time.Time `json:"starts_at"`
	EndsAt   time.Time `json:"ends_at"`
}

type Query struct {
	CompanyID      string
	BranchID       string
	ProfessionalID string
	ServiceID      string
	Date           time.Time
}

type ServiceInfo struct {
	DurationMinutes int
}

type WorkingHour struct {
	Weekday  int
	StartsAt string
	EndsAt   string
	Active   bool
}

type BusyInterval struct {
	StartsAt time.Time
	EndsAt   time.Time
}

type Repository interface {
	GetServiceInfo(ctx context.Context, serviceID string) (ServiceInfo, error)
	ListWorkingHours(ctx context.Context, companyID, branchID, professionalID string, weekday int) ([]WorkingHour, error)
	ListBusyIntervals(ctx context.Context, companyID, branchID, professionalID string, day time.Time) ([]BusyInterval, error)
}

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) AvailableSlots(ctx context.Context, query Query) ([]Slot, error) {
	service, err := s.repo.GetServiceInfo(ctx, query.ServiceID)
	if err != nil {
		return nil, err
	}
	duration := time.Duration(service.DurationMinutes) * time.Minute
	if duration <= 0 {
		duration = 30 * time.Minute
	}

	weekday := int(query.Date.Weekday())
	hours, err := s.repo.ListWorkingHours(ctx, query.CompanyID, query.BranchID, query.ProfessionalID, weekday)
	if err != nil {
		return nil, err
	}
	busy, err := s.repo.ListBusyIntervals(ctx, query.CompanyID, query.BranchID, query.ProfessionalID, query.Date)
	if err != nil {
		return nil, err
	}

	var slots []Slot
	for _, wh := range hours {
		if !wh.Active {
			continue
		}
		start, err := combineDateAndClock(query.Date, wh.StartsAt)
		if err != nil {
			return nil, err
		}
		end, err := combineDateAndClock(query.Date, wh.EndsAt)
		if err != nil {
			return nil, err
		}
		for cursor := start; !cursor.Add(duration).After(end); cursor = cursor.Add(30 * time.Minute) {
			candidate := Slot{StartsAt: cursor, EndsAt: cursor.Add(duration)}
			if !overlapsBusy(candidate, busy) {
				slots = append(slots, candidate)
			}
		}
	}
	return slots, nil
}

func combineDateAndClock(date time.Time, clock string) (time.Time, error) {
	t, err := time.Parse("15:04:05", clock)
	if err != nil {
		t, err = time.Parse("15:04", clock)
		if err != nil {
			return time.Time{}, err
		}
	}
	return time.Date(date.Year(), date.Month(), date.Day(), t.Hour(), t.Minute(), 0, 0, date.Location()), nil
}

func overlapsBusy(slot Slot, busy []BusyInterval) bool {
	for _, item := range busy {
		if slot.StartsAt.Before(item.EndsAt) && slot.EndsAt.After(item.StartsAt) {
			return true
		}
	}
	return false
}
