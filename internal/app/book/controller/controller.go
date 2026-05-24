package controller

import (
	"ws-caching/internal/app/book/service"
	bookdto "ws-caching/internal/domain/dto/book"
	responsedto "ws-caching/internal/domain/dto/response"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

type BookController struct {
	bookService service.IBookService
	validate    *validator.Validate
}

func New(bookService service.IBookService, validate *validator.Validate) *BookController {
	return &BookController{
		bookService: bookService,
		validate:    validate,
	}
}

func (c *BookController) bindAndValidate(ctx fiber.Ctx, req any) error {
	if err := ctx.Bind().Body(req); err != nil {
		return err
	}
	return c.validate.Struct(req)
}

func (c *BookController) AddBook(ctx fiber.Ctx) error {
	var req bookdto.AddBookRequest
	if err := c.bindAndValidate(ctx, &req); err != nil {
		return ctx.Status(400).JSON(responsedto.Response{
			Message: "invalid request body",
		})
	}

	resp, err := c.bookService.AddBook(&req)
	if err != nil {
		return ctx.Status(500).JSON(responsedto.Response{
			Message: err.Error(),
		})
	}

	return ctx.Status(201).JSON(responsedto.Response{
		Message: "success",
		Data:    resp,
	})
}

func (c *BookController) GetBookById(ctx fiber.Ctx) error {
	id := ctx.Params("id")
	bookID, err := uuid.Parse(id)
	if err != nil {
		return ctx.Status(400).JSON(responsedto.Response{
			Message: "invalid book ID",
		})
	}

	resp, err := c.bookService.GetBookById(bookID)
	if err != nil {
		return ctx.Status(404).JSON(responsedto.Response{
			Message: err.Error(),
		})
	}

	return ctx.Status(200).JSON(responsedto.Response{
		Message: "success",
		Data:    resp,
	})
}

func (c *BookController) GetAllBooks(ctx fiber.Ctx) error {
	responses, err := c.bookService.GetAllBooks()
	if err != nil {
		return ctx.Status(500).JSON(responsedto.Response{
			Message: err.Error(),
		})
	}

	return ctx.Status(200).JSON(responsedto.Response{
		Message: "success",
		Data:    responses,
	})
}

func (c *BookController) UpdateBook(ctx fiber.Ctx) error {
	id := ctx.Params("id")

	var req bookdto.UpdateBookRequest
	if err := c.bindAndValidate(ctx, &req); err != nil {
		return ctx.Status(400).JSON(responsedto.Response{
			Message: "invalid request body",
		})
	}

	bookID, err := uuid.Parse(id)
	if err != nil {
		return ctx.Status(400).JSON(responsedto.Response{
			Message: "invalid book ID",
		})
	}

	err = c.bookService.UpdateBook(bookID, &req)
	if err != nil {
		return ctx.Status(500).JSON(responsedto.Response{
			Message: err.Error(),
		})
	}

	return ctx.Status(200).JSON(responsedto.Response{
		Message: "success",
	})
}

func (c *BookController) DeleteBook(ctx fiber.Ctx) error {
	id := ctx.Params("id")

	bookID, err := uuid.Parse(id)
	if err != nil {
		return ctx.Status(400).JSON(responsedto.Response{
			Message: "invalid book ID",
		})
	}

	err = c.bookService.DeleteBook(bookID)
	if err != nil {
		return ctx.Status(500).JSON(responsedto.Response{
			Message: err.Error(),
		})
	}

	return ctx.Status(200).JSON(responsedto.Response{
		Message: "success",
	})
}
