package domain

type SimulationType string

type FinishGrade string

const (
	SimulationTypeVivienda     SimulationType = "vivienda"
	SimulationTypeRemodelacion SimulationType = "remodelacion"
	SimulationTypeComercial    SimulationType = "comercial"

	FinishGradeBasico   FinishGrade = "basico"
	FinishGradeEstandar FinishGrade = "estandar"
	FinishGradePremium  FinishGrade = "premium"
)

type Simulation struct {
	ID           string
	ProjectID    string
	Type         SimulationType
	AreaM2       float64
	Floors       int
	FinishGrade  FinishGrade
	Notes        string
	CreatedAt    string
	UpdatedAt    string
}
