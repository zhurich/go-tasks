package product

import (
	"log"
	"net/http"

	"gorm.io/gorm"

	"order-api/pkg/req"
	"order-api/pkg/res"
)

type Handler struct {
	db *gorm.DB
}

func NewHandler(router *http.ServeMux, db *gorm.DB) {
	h := &Handler{db: db}
	router.HandleFunc("POST /product", h.create)
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	body, err := req.Body[CreateRequest](r)
	if err != nil {
		res.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	res.JSON(w, http.StatusOK, body)

	p := Product{
		Name:        body.Name,
		Description: body.Description,
		Images:      body.Images,
		Price:       body.Price,
	}
	if err := h.db.WithContext(r.Context()).Create(&p).Error; err != nil {
		log.Println("создание продукта:", err)
		res.Error(w, http.StatusInternalServerError, "внутренняя ошибка")
		return
	}
	res.JSON(w, http.StatusCreated, CreateResponse{ID: p.ID})
}
