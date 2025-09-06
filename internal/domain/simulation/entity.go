package simulation

import (
	"time"
)

type Simulation struct {
	ID          string    // UUID
	ProjectID   string
	Type        string
	AreaM2      float64
	Floors      int
	FinishGrade string
	Params      any
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
