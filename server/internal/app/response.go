package app

type APIResponse struct {
	Code      int         `json:"code"`
	Message   string      `json:"message"`
	Data      interface{} `json:"data,omitempty"`
	RequestID string      `json:"request_id"`
}

func SuccessResponse(requestID string, data interface{}) APIResponse {
	return APIResponse{
		Code:      0,
		Message:   "ok",
		Data:      data,
		RequestID: requestID,
	}
}
