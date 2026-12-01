package auth

import (
	"SSO/delivery/dto"
	"SSO/logevent"
	"SSO/services/auth"
	"SSO/session"
	"SSO/user"
	"bytes"
	"errors"
	"html/template"
	"net/http"

	"github.com/labstack/echo/v5"
)

func CheckSessionHandler(auth auth.AuthService, tmpl *template.Template) echo.HandlerFunc {
	return func(c *echo.Context) error {
		var buf bytes.Buffer
		cookieIns, errCookie := c.Cookie(cookieName)
		if errCookie != nil {
			return c.Redirect(http.StatusFound, "/login") //Check if cookie does not exist , then user will be redirected to login page
		}
		sessionID := cookieIns.Value
		userIns, errCheckSession := auth.CheckSession(sessionID)
		if errCheckSession != nil {
			if errors.Is(errCheckSession, session.ErrNotFound) {
				c.Logger().Warn("session not found", logevent.KeyEvent, logevent.SessionNotFound)
			} else if errors.Is(errCheckSession, user.ErrNotFound) {
				c.Logger().Warn("session found but user not exists", logevent.KeyEvent, logevent.SessionUserMissing)
			} else {
				return errCheckSession
			}
			return c.Redirect(http.StatusFound, "/login")
		}

		if err := tmpl.ExecuteTemplate(&buf, "me.html", dto.MePage{Username: userIns.UserName}); err != nil {
			return err
		}
		return c.HTML(http.StatusOK, buf.String())
	}

}
