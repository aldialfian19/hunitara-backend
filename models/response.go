package models

// APIResponse is the standard API response wrapper
type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
	Details string      `json:"details,omitempty"`
}

// SuccessResponse creates a success response
func SuccessResponse(data interface{}, message ...string) APIResponse {
	msg := ""
	if len(message) > 0 {
		msg = message[0]
	}
	return APIResponse{
		Success: true,
		Message: msg,
		Data:    data,
	}
}

// ErrorResponse creates an error response
func ErrorResponse(error string, details ...string) APIResponse {
	det := ""
	if len(details) > 0 {
		det = details[0]
	}
	return APIResponse{
		Success: false,
		Error:   error,
		Details: det,
	}
}

// HealthResponse for health check endpoint
type HealthResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}