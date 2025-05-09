package repository

import (
	"github.com/dopeCape/merger/internall/ports/observibility"
	repo "github.com/dopeCape/merger/internall/ports/repository"
	"gorm.io/gorm"
)

type Repository struct {
	db  *gorm.DB
	obs *observibility.Observibility
}

func NewRepository(db *gorm.DB, obs *observibility.Observibility) repo.Repository {
	return &Repository{
		db:  db,
		obs: obs,
	}
}
