package response

import (
	"errors"
	"log/slog"

	"github.com/gofiber/fiber/v2"

	"github.com/YIDTech/yuyuid-core/dictionary"
)

func Locale(c *fiber.Ctx) dictionary.Locale {
	if v, ok := c.Locals("locale").(dictionary.Locale); ok && dictionary.Has(v) {
		return v
	}
	if lang := dictionary.Locale(c.Get("Accept-Language")); dictionary.Has(lang) {
		return lang
	}
	return dictionary.DefaultLocale
}

func Msg(c *fiber.Ctx, keyOrText string, params dictionary.Params) string {
	return dictionary.T(Locale(c), keyOrText, params)
}

type Schema struct {
	Errors  any    `json:"errors"`
	Message string `json:"message"`
	Code    string `json:"code"`
}

type Envelope struct {
	Schema     Schema `json:"schema"`
	Data       any    `json:"data"`
	Pagination any    `json:"pagination,omitempty"`
}

func JSON(c *fiber.Ctx, status int, env Envelope) error {
	return c.Status(status).JSON(env)
}

func OK(c *fiber.Ctx, s Schema, data any) error {
	code := s.Code
	if code == "" {
		code = CodeSuccess
	}
	msg := Msg(c, s.Message, nil)
	return JSON(c, fiber.StatusOK, Envelope{
		Schema: Schema{
			Errors:  s.Errors,
			Message: msg,
			Code:    code,
		},
		Data: data,
	})
}

func Created(c *fiber.Ctx, data any, message string, params ...dictionary.Params) error {
	return JSON(c, fiber.StatusCreated, Envelope{
		Schema: Schema{
			Message: Msg(c, message, firstParams(params)),
			Code:    CodeSuccess,
		},
		Data: data,
	})
}

func Accepted(c *fiber.Ctx, data any, message string, params ...dictionary.Params) error {
	return JSON(c, fiber.StatusAccepted, Envelope{
		Schema: Schema{
			Message: Msg(c, message, firstParams(params)),
			Code:    CodeSuccess,
		},
		Data: data,
	})
}

func List(c *fiber.Ctx, data any, pagination any, message string, params ...dictionary.Params) error {
	return JSON(c, fiber.StatusOK, Envelope{
		Schema: Schema{
			Code:    CodeSuccess,
			Message: Msg(c, message, firstParams(params)),
		},
		Data:       data,
		Pagination: pagination,
	})
}

func firstParams(params []dictionary.Params) dictionary.Params {
	if len(params) > 0 {
		return params[0]
	}
	return nil
}

func ErrorHandler(c *fiber.Ctx, err error) error {
	if apiErr, ok := errors.AsType[*APIError](err); ok {
		var errBody any
		if apiErr.Fields != nil {
			errBody = apiErr.Fields
		}
		return JSON(c, apiErr.Status, Envelope{
			Schema: Schema{
				Code:    apiErr.Code,
				Errors:  errBody,
				Message: Msg(c, apiErr.Message, apiErr.Params),
			},
			Data: nil,
		})
	}

	if fe, ok := errors.AsType[*fiber.Error](err); ok {
		return JSON(c, fe.Code, Envelope{
			Schema: Schema{
				Message: fe.Message,
				Code:    CodeGeneral,
			},
			Data: nil,
		})
	}

	slog.Error("unhandled error", "error", err, "path", c.Path())
	return JSON(c, fiber.StatusInternalServerError, Envelope{
		Schema: Schema{
			Message: err.Error(),
			Code:    CodeInternal,
		},
	})
}
