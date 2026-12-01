package mv

import "github.com/labstack/echo/v5"

func SetRequestID() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			reqID := c.Response().Header().Get("X-Request-Id")
			c.SetLogger(c.Logger().With("request_id", reqID))
			return next(c)
		}
	}
}
