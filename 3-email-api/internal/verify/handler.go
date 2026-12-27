package verify

import (
	"crypto/rand"
	"email-api/configs"
	"encoding/json"
	"log"
	"net/http"
	"net/mail"
)

type Handler struct {
	conf    *configs.Config
	storage *Storage
}

func NewHandler(router *http.ServeMux, conf *configs.Config, storage *Storage) {
	h := &Handler{
		conf:    conf,
		storage: storage,
	}

	router.HandleFunc("POST /send", h.send)
	router.HandleFunc("GET /verify/{hash}", h.verify)
}

func (h *Handler) send(w http.ResponseWriter, r *http.Request) {
	var body sendRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "некорректный JSON", http.StatusBadRequest)
		return
	}

	addr, err := mail.ParseAddress(body.Email)

	if err != nil {
		http.Error(w, "некорректный email", http.StatusBadRequest)
		return
	}

	hash := rand.Text()
	if err := h.storage.Save(hash, addr.Address); err != nil {
		log.Println("сохранение: ", err)
		http.Error(w, "внутренняя ошибка", http.StatusInternalServerError)
		return
	}
	if err := sendLink(h.conf, addr.Address, hash); err != nil {
		log.Println("отправка: ", err)
		h.storage.Delete(hash)
		http.Error(w, "письмо не отправлено", http.StatusBadGateway)
		return
	}
	writeJSON(w, sendResponse{Message: "письмо отправлено"})
}

func (h *Handler) verify(w http.ResponseWriter, r *http.Request) {
	ok, err := h.storage.Delete(r.PathValue("hash"))
	if err != nil {
		log.Println("проверка:", err)
		http.Error(w, "внутренняя ошибка", http.StatusInternalServerError)
		return
	}

	writeJSON(w, ok)
}

func writeJSON(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/type")
	json.NewEncoder(w).Encode(data)
}
