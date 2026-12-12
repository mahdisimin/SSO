package auth

import (
	"SSO/apperr"
	"SSO/config"
	"SSO/delivery/dto"
	"SSO/delivery/httperr"
	"SSO/logevent"
	"SSO/services/auth"
	"SSO/user"
	"bytes"
	"errors"
	"html/template"
	"net/http"
	"time"

	"github.com/labstack/echo/v5"
)

const CookieName = "SSO_session"

func LoginPageHandler(tmpl *template.Template) echo.HandlerFunc {
	return func(c *echo.Context) error {
		var buf bytes.Buffer
		returnTo := c.QueryParam("return_to")
		if err := tmpl.ExecuteTemplate(&buf, "login.html", dto.LoginPage{ReturnTo: returnTo}); err != nil {
			return err
		}
		return c.HTML(http.StatusOK, buf.String())
	}

}

func LoginHandler(auth auth.AuthService, conf config.Config, tmpl *template.Template) echo.HandlerFunc {
	return func(c *echo.Context) error {
		var buf bytes.Buffer
		loginReq := dto.LoginRequest{}
		if err := c.Bind(&loginReq); err != nil {
			return err
		}
		if err := loginReq.Validate(); err != nil {
			if errTmp := tmpl.ExecuteTemplate(&buf, "login.html", dto.LoginPage{
				Username: loginReq.Username,
				Error:    user.ErrInvalidCredentials.Error(),
				ReturnTo: loginReq.ReturnTo,
			}); errTmp != nil {
				return errTmp
			}
			c.Logger().Warn("login request validation failed", logevent.KeyEvent, logevent.LoginFailed)
			return c.HTML(httperr.StatusOf(apperr.KindInvalid), buf.String())

		}
		sessionIns, errLogin := auth.Login(loginReq.Username, loginReq.Password)
		if errLogin != nil {
			if errors.Is(errLogin, user.ErrInvalidCredentials) {
				c.Logger().Warn(
					"login failed",
					logevent.KeyEvent, logevent.LoginFailed,
					logevent.KeyUsername, loginReq.Username,
					logevent.KeyError, errLogin)

				if errTmp := tmpl.ExecuteTemplate(&buf, "login.html", dto.LoginPage{
					Username: loginReq.Username,
					Error:    user.ErrInvalidCredentials.Error(),
					ReturnTo: loginReq.ReturnTo,
				}); errTmp != nil {
					return errTmp
				}
				kindErr := apperr.KindOf(errLogin)
				httpStatusCode := httperr.StatusOf(kindErr)
				return c.HTML(httpStatusCode, buf.String())
			}
			return errLogin

		}
		c.SetCookie(&http.Cookie{
			Name:     CookieName,
			Value:    sessionIns.ID,
			Path:     "/",
			MaxAge:   int(time.Until(sessionIns.ExpiresAt).Seconds()),
			Secure:   conf.CookieSecure,
			HttpOnly: true,
			SameSite: http.SameSiteLaxMode,
		})

		c.Logger().Info("login success",
			logevent.KeyEvent, logevent.LoginSucceeded,
			logevent.KeyUsername, loginReq.Username)

		if ok := loginReq.ValidateReturnURL(); ok == true {
			return c.Redirect(http.StatusSeeOther, loginReq.ReturnTo)
		}
		c.Logger().Info("unsafe URL has been passed",
			logevent.KeyEvent, logevent.UnsafeReturnUri,
			logevent.KeyUsername, loginReq.Username)
		return c.Redirect(http.StatusSeeOther, "/me")
	}
}
