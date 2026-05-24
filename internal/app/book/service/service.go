package service

import (
	"errors"

	"ws-caching/internal/app/book/repository"
	bookdto "ws-caching/internal/domain/dto/book"
	"ws-caching/internal/domain/entity"

	"github.com/google/uuid"
)

type IBookService interface {
	AddBook(request *bookdto.AddBookRequest) (*bookdto.BookResponse, error)
	GetBookById(id uuid.UUID) (*bookdto.BookResponse, error)
	GetAllBooks() ([]bookdto.BookResponse, error)
	UpdateBook(id uuid.UUID, request *bookdto.UpdateBookRequest) error
	DeleteBook(id uuid.UUID) error
}

type BookService struct {
	bookRepository repository.IBookRepository
}

func New(
	bookRepository repository.IBookRepository,
) IBookService {
	return &BookService{
		bookRepository: bookRepository,
	}
}

func toBookResponse(book *entity.Book) *bookdto.BookResponse {
	return &bookdto.BookResponse{
		ID:       book.ID.String(),
		Title:    book.Title,
		Author:   book.Author,
		Synopsis: book.Synopsis,
	}
}

func (s *BookService) AddBook(request *bookdto.AddBookRequest) (*bookdto.BookResponse, error) {
	book := &entity.Book{
		Title:    request.Title,
		Author:   request.Author,
		Synopsis: request.Synopsis,
	}

	err := s.bookRepository.Create(book)
	if err != nil {
		return nil, errors.New("failed to add book")
	}

	return toBookResponse(book), nil
}

func (s *BookService) GetBookById(id uuid.UUID) (*bookdto.BookResponse, error) {

	book, err := s.bookRepository.FindById(id)
	if err != nil {
		return nil, errors.New("failed to find book")
	}
	if book == nil {
		return nil, errors.New("book not found")
	}

	return toBookResponse(book), nil
}

func (s *BookService) GetAllBooks() ([]bookdto.BookResponse, error) {
	books, err := s.bookRepository.FindAll()
	if err != nil {
		return nil, errors.New("failed to find books")
	}

	var responses []bookdto.BookResponse
	for _, b := range books {
		responses = append(responses, *toBookResponse(&b))
	}

	return responses, nil
}

func (s *BookService) UpdateBook(id uuid.UUID, request *bookdto.UpdateBookRequest) error {
	book, err := s.bookRepository.FindById(id)
	if err != nil {
		return errors.New("failed to find book")
	}

	if book == nil {
		return errors.New("book not found")
	}

	book.Title = request.Title
	book.Author = request.Author
	book.Synopsis = request.Synopsis

	err = s.bookRepository.UpdateById(book)
	if err != nil {
		return errors.New("failed to update book")
	}

	return nil
}

func (s *BookService) DeleteBook(id uuid.UUID) error {
	book, err := s.bookRepository.FindById(id)
	if err != nil {
		return errors.New("failed to find book")
	}

	if book == nil {
		return errors.New("book not found")
	}

	err = s.bookRepository.DeleteById(id)
	if err != nil {
		return errors.New("failed to delete book")
	}

	return nil
}
