package product

import (
	"ecommerce/domain"
	"ecommerce/utils"
	"net/http"
	"strconv"
)

type Pagination struct {
	Data       []*domain.Product `json:"data"`
	Page       int64             `json:"page"`
	Limit      int64             `json:"limit"`
	TotalItems int64             `json:"totalItems"`
	TotalPages int64             `json:"totalPages"`
}

func (h *Handler) GetProducts(w http.ResponseWriter, r *http.Request) {
	reqQuery := r.URL.Query()

	pageAsStr := reqQuery.Get("page")
	limitAsStr := reqQuery.Get("limit")

	page, _ := strconv.ParseInt(pageAsStr, 10, 64)
	limit, _ := strconv.ParseInt(limitAsStr, 10, 64)

	if page <= 0 {
		page = 1
	}

	if limit <= 0 {
		limit = 10
	}

	products, err := h.svc.List(page, limit)

	if err != nil {
		utils.SendError(w, http.StatusInternalServerError, "Internal server error")
		return
	}

	cnt, err := h.svc.Count()

	if err != nil {
		utils.SendError(w, http.StatusInternalServerError, "Internal server error")
		return
	}

	paginatedData := Pagination{
		Data:       products,
		Page:       page,
		Limit:      limit,
		TotalItems: cnt,
		TotalPages: cnt / limit,
	}

	utils.SendData(w, http.StatusOK, paginatedData)
}
