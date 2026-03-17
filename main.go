package main

import (
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"strings"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"

	"echo-ticket-api/internal/handlers"
	"echo-ticket-api/internal/store"
	customvalidator "echo-ticket-api/internal/validator"

	govalidator "github.com/go-playground/validator/v10"
)

func main() {
	e := echo.New()
	e.HideBanner = true

	v := govalidator.New()
	v.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
		if name == "-" || name == "" {
			return ""
		}
		return name
	})

	e.Validator =  &customvalidator.CustomValidator{Validator: v}
	e.HTTPErrorHandler = customHTTPErrorHandler

    e.Use(middleware.RequestID())
    e.Use(middleware.Logger())
    e.Use(middleware.Recover())

	ticketStore := store.NewMemoryStore()
	ticketHandler := handlers.NewTicketHandler(ticketStore)

	e.GET("/health", ticketHandler.Health)

	tickets := e.Group("/tickets")
	tickets.GET("", ticketHandler.List)
	tickets.GET("/:id", ticketHandler.GetByID)
	tickets.POST("", ticketHandler.Create)
	tickets.PUT("/:id", ticketHandler.Update)
	tickets.PUT("/:id/status", ticketHandler.UpdateStatus)
	tickets.DELETE("/:id", ticketHandler.Delete)

	e.Start(":8080")
	e.Logger.Fatal(e.Start(":8080"))
}

func customHTTPErrorHandler(err error, c echo.Context) {
	if c.Response().Committed {
		return
	}

	var validationErrors govalidator.ValidationErrors
	if errors.As(err, &validationErrors) {
		details := make(map[string]string, len(validationErrors))

		for _, fieldErr := range validationErrors {
			field := fieldErr.Field()
			details[field] = validationMessage(fieldErr.Tag(), fieldErr.Param())
		}

		_ = c.JSON(http.StatusBadRequest, map[string]any{
			"error": "validation failed",
			"details": details,
		})
		return
	}

	var echoErr *echo.HTTPError
	if errors.As(err, &echoErr) {
		message := "internal server error"
		if echoErr.Message != nil {
			message = fmt.Sprint(echoErr.Message)
		}

		switch echoErr.Code {
		case http.StatusNotFound:
			if message == "Not Found" {
				message = "resource not found"
			}
		case http.StatusMethodNotAllowed:
			if message == "Method Not Allowed" {
				message = "method not allowed"
			}
		}

	    _ = c.JSON(echoErr.Code, map[string]any{
			"error": message,
		})
		return
	}

	_ = c.JSON(http.StatusInternalServerError, map[string]any{
		"error": "internal server error",
	})
}

func validationMessage(tag, param string) string {
	switch tag {
	case "required":
		return "this field is required"
	case "min":
		return fmt.Sprintf("minimum length is %s", param)
	case "max":
		return fmt.Sprintf("maximum length is %s", param)
	case "oneof":
		return fmt.Sprintf("must be one of: %s", param)
	default:
		return fmt.Sprintf("validation failed on rule '%s'", tag)
	}
}