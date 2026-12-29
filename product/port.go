package product

import (
	"ecommerce/domain"
	productHandler "ecommerce/rest/handlers/product"
)

type Service interface {
	productHandler.Service
}

type ProductRepo interface {
	Create(domain.Product) (*domain.Product, error)
	Get(int) (*domain.Product, error)
	List(page, limit int64) ([]*domain.Product, error)
	Delete(int) error
	Count() (int64, error)
	Update(domain.Product) (*domain.Product, error)
}
