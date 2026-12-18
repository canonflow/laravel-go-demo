package dto

type APIResponse struct {
	Status bool `json:"status"`
	Data   any  `json:"data,omitempty"`
}
