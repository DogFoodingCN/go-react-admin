package dto

type Item struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Remark string `json:"remark"`
}

type CreateItemRequest struct {
	Title  string `json:"title"  binding:"required"`
	Remark string `json:"remark"`
}

type UpdateItemRequest struct {
	Title  *string `json:"title"`
	Remark *string `json:"remark"`
}
