package dto

import (
	"github.com/go-playground/validator/v10"
)

type SimulationCreateRequest struct {
	ProjectID    string      `json:"project_id" validate:"required,uuid4"`
	Type         string      `json:"type" validate:"required"`
	AreaM2       float64     `json:"area_m2" validate:"required,gt=0"`
	Floors       int         `json:"floors" validate:"required,gt=0"`
	FinishGrade  string      `json:"finish_grade" validate:"required"`
	Params       interface{} `json:"params" validate:"required"`
}

func (r *SimulationCreateRequest) Validate() error {
	validate := validator.New()
	return validate.Struct(r)
}
