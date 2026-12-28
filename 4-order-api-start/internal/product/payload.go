package product

type CreateRequest struct {
	Name        string   `json:"name" validate:"required,max=100"`
	Description string   `json:"description"`
	Images      []string `json:"images" validate:"dive,url"`
	Price       uint     `json:"price" validate:"required"`
}

type CreateResponse struct {
	ID uint `json:"id"`
}
