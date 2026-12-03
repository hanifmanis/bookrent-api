package model

type Response struct {
	ResponseCode string `json:"response_code" example:"00"`
	ResponseDesc string `json:"response_desc" example:"Success"`
	ResponseData any    `json:"response_data"`
}
