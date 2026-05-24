package server

import (
	"fmt"
	bookcontroller "ws-caching/internal/app/book/controller"
	bookrepository "ws-caching/internal/app/book/repository"
	bookservice "ws-caching/internal/app/book/service"
	"ws-caching/internal/infra/database"
	"ws-caching/internal/infra/env"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/recover"
)

func Start() error {
	cfg, err := env.Load()
	if err != nil {
		return err
	}

	db, err := database.NewConnection(cfg)
	if err != nil {
		return err
	}

	validator := validator.New()

	app := fiber.New()
	app.Use(recover.New())

	bookRepo := bookrepository.New(db)
	bookSvc := bookservice.New(bookRepo)
	bookCtrl := bookcontroller.New(bookSvc, validator)

	bookRoutes := app.Group("/api/books")
	bookRoutes.Post("/", bookCtrl.AddBook)
	bookRoutes.Get("/", bookCtrl.GetAllBooks)
	bookRoutes.Get("/:id", bookCtrl.GetBookById)
	bookRoutes.Put("/:id", bookCtrl.UpdateBook)
	bookRoutes.Delete("/:id", bookCtrl.DeleteBook)

	return app.Listen(fmt.Sprintf("%s:%d", cfg.AppHost, cfg.AppPort))
}
