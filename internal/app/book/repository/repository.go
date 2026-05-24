package repository

import (
	"errors"
	"ws-caching/internal/domain/entity"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type IBookRepository interface {
	Create(book *entity.Book) error
	FindById(id uuid.UUID) (*entity.Book, error)
	FindAll() ([]entity.Book, error)
	UpdateById(book *entity.Book) error
	DeleteById(id uuid.UUID) error
}

type BookRepository struct {
	db *gorm.DB
}

func New(db *gorm.DB) IBookRepository {
	return &BookRepository{
		db: db,
	}
}

func (r *BookRepository) Create(book *entity.Book) error {
	return r.db.Create(book).Error
}

func (r *BookRepository) FindById(id uuid.UUID) (*entity.Book, error) {
	var book entity.Book

	err := r.db.
		Where("id = ?", id).
		First(&book).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	return &book, nil
}

func (r *BookRepository) FindAll() ([]entity.Book, error) {
	var books []entity.Book

	err := r.db.
		Find(&books).Error

	if err != nil {
		return nil, err
	}

	return books, nil
}

func (r *BookRepository) UpdateById(book *entity.Book) error {
	return r.db.Model(&entity.Book{}).Where("id = ?", book.ID).Updates(book).Error
}

func (r *BookRepository) DeleteById(id uuid.UUID) error {
	return r.db.Delete(&entity.Book{ID: id}).Error
}
