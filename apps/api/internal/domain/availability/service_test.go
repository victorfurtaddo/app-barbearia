package availability

import (
	"context"
	"testing"
	"time"
)

type fakeRepo struct{}

func (fakeRepo) GetServiceInfo(ctx context.Context, serviceID string) (ServiceInfo, error) {
	return ServiceInfo{DurationMinutes: 30}, nil
}
func (fakeRepo) ListWorkingHours(ctx context.Context, companyID, branchID, professionalID string, weekday int) ([]WorkingHour, error) {
	return []WorkingHour{{Weekday: weekday, StartsAt: "09:00", EndsAt: "10:30", Active: true}}, nil
}
func (fakeRepo) ListBusyIntervals(ctx context.Context, companyID, branchID, professionalID string, day time.Time) ([]BusyInterval, error) {
	return []BusyInterval{{StartsAt: time.Date(2026, 6, 16, 9, 30, 0, 0, time.UTC), EndsAt: time.Date(2026, 6, 16, 10, 0, 0, 0, time.UTC)}}, nil
}

func TestAvailableSlotsSkipsBusyIntervals(t *testing.T) {
	svc := NewService(fakeRepo{})
	slots, err := svc.AvailableSlots(context.Background(), Query{
		CompanyID: "company", BranchID: "branch", ProfessionalID: "pro", ServiceID: "service",
		Date: time.Date(2026, 6, 16, 0, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(slots) != 2 {
		t.Fatalf("expected 2 slots, got %d", len(slots))
	}
	if slots[0].StartsAt.Hour() != 9 || slots[0].StartsAt.Minute() != 0 {
		t.Fatalf("unexpected first slot: %s", slots[0].StartsAt)
	}
	if slots[1].StartsAt.Hour() != 10 || slots[1].StartsAt.Minute() != 0 {
		t.Fatalf("unexpected second slot: %s", slots[1].StartsAt)
	}
}
