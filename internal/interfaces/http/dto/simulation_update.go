package dto

type SimulationUpdateRequest struct {
	Type        string      `json:"type"`
	AreaM2      float64     `json:"area_m2"`
	Floors      int         `json:"floors"`
	FinishGrade string      `json:"finish_grade"`
	Params      interface{} `json:"params"`
}
