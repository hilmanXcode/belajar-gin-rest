package helpers

type Response struct {
	Message string      `json:"message"`
	Success bool        `json:"success"`
	Code    int         `json:"code"`
	Data    interface{} `json:"data"`
}

func APIResponse(code int, success bool, message string, data interface{}) Response {
	return Response{
		Message: message,
		Success: success,
		Code:    code,
		Data:    data,
	}
}
