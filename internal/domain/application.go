package domain

import (
	"time"

	"github.com/google/uuid"
)

type Application struct {
	ID        uuid.UUID
	Company   string
	Position  string
	URL       string
	SalaryMin *int64
	SalaryMax *int64
	Status    ApplicationStatus
	CreatedAt time.Time
	UpdatedAt time.Time
}
