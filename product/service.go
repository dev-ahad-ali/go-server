package product

import "ecommerce/domain"

type service struct {
	prdctRepo ProductRepo
}

func NewService(prdctRepo ProductRepo) Service {
	return &service{
		prdctRepo: prdctRepo,
	}
}

func (svc *service) Create(product domain.Product) (*domain.Product, error) {
	return svc.prdctRepo.Create(product)
}

func (svc *service) Get(productId int) (*domain.Product, error) {
	return svc.prdctRepo.Get(productId)
}

func (svc *service) List(page, limit int64) ([]*domain.Product, error) {
	return svc.prdctRepo.List(page, limit)
}

func (svc *service) Delete(productId int) error {
	return svc.prdctRepo.Delete(productId)
}

func (svc *service) Update(product domain.Product) (*domain.Product, error) {
	return svc.prdctRepo.Update(product)
}

func (svc *service) Count() (int64, error) {
	return svc.prdctRepo.Count()
}
