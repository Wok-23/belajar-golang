package helpers

// ResponseData struct untuk response JSON
type ResponseData struct {
	Message string      `json:"message"`
	Errors  interface{} `json:"errors"`
	Data    interface{} `json:"data"`
}

// ReturnResponse membuat response berdasarkan kondisi error dan data
func ReturnResponse(message string, err error, data interface{}) ResponseData {
	if err != nil {
		return ResponseData{
			Message: err.Error(),
			Errors:  err,
			Data:    nil,
		}
	}

	return ResponseData{
		Message: message,
		Errors:  nil,
		Data:    data,
	}
}
