package application

type EnvVarDTO struct {
	ID          string `json:"id"`
	Key         string `json:"key"`
	MaskedValue string `json:"maskedValue"`
	Scope       string `json:"scope"`
	CreatedAt   string `json:"createdAt"`
	UpdatedAt   string `json:"updatedAt"`
}
