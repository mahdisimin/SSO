package httperr

import (
	"SSO/apperr"
	"SSO/logevent"
	"errors"
	"net/http"

	"github.com/labstack/echo/v5"
)

func ErrorHandler() echo.HTTPErrorHandler {
	return func(c *echo.Context, err error) {
		status := http.StatusInternalServerError
		message := http.StatusText(status)
		var sc echo.HTTPStatusCoder
		var e *apperr.Error
		if r, _ := echo.UnwrapResponse(c.Response()); r != nil && r.Committed {
			return
		}
		if errors.As(err, &e) {
			status = statusOf(apperr.KindOf(err))
			if status < http.StatusInternalServerError {
				if e.Message != "" {
					message = e.Message
				} else {
					message = http.StatusText(status)
				}
			}
		} else if errors.As(err, &sc) {
			if statusTmp := sc.StatusCode(); statusTmp != 0 {
				status = statusTmp
			}
			message = http.StatusText(status)
		}
		if err := c.JSON(status, map[string]string{"message": message}); err != nil {
			c.Logger().Error("err on sending response",
				logevent.KeyEvent, logevent.SendResponseFailed)
		}
	}
}

func statusOf(kind apperr.Kind) int {
	switch kind {
	case apperr.KindInvalid:
		return http.StatusBadRequest
	case apperr.KindUnauthorized:
		return http.StatusUnauthorized
	case apperr.KindForbidden:
		return http.StatusForbidden
	case apperr.KindNotFound:
		return http.StatusNotFound
	case apperr.KindInternal:
		return http.StatusInternalServerError
	case apperr.KindConflict:
		return http.StatusConflict
	default:
		return http.StatusInternalServerError
	}
}
