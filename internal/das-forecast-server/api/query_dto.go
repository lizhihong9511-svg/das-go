package api

type ModelQueryPageDTO struct {
	Page          *int64 `json:"page"`
	Rows          *int64 `json:"rows"`
	ModelType     string `json:"model_type"`
	AlgorithmType string `json:"algorithm_type"`
	StartTime     string `json:"start_time"`
	EndTime       string `json:"end_time"`
	ModelName     string `json:"model_name"`
	Status        string `json:"status"`
}
