package tripssaver

import (
	"context"
	"mini-trips-svc/internal"
	"testing"
	"time"

	"github.com/google/uuid"
)

const layout = "02-01-2006"

func TestSaverTripSuccess(t *testing.T) {
	svc := NewTrip()
	ctx := context.Background()
	uuid, _ := uuid.NewUUID()
	startDate, _ := time.Parse(layout, "19-10-2025")
	endDate, _ := time.Parse(layout, "25-10-2025")
	req := internal.TripRequest{
		ID:        uuid.String(),
		Tittle:    "Viaje a Europa",
		Country:   "Italia",
		StartDate: startDate,
		EndDate:   endDate,
		Price:     852.60,
		Status:    "PLANNED",
	}
	_, err := svc.Save(ctx, req)
	if err != nil {
		t.Errorf("Error should be nil but was %v", err)
	}
}
