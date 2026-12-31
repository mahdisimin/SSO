package handler

import (
	"SSO/apps/sampleapp/config"
	"SSO/apps/sampleapp/delivery/dto"
	"SSO/apps/sampleapp/logevent"
	"bytes"
	"html/template"
	"net/http"

	"github.com/labstack/echo/v5"
)

func render(c *echo.Context, tmpl *template.Template, status int, page dto.HomePage) error {
	var buf bytes.Buffer
	if err := tmpl.ExecuteTemplate(&buf, "home.html", page); err != nil {
		return err
	}
	return c.HTML(status, buf.String())
}

// loginFailed logs the real cause and shows a short message on the home page.
// Never log tokens, the code or the client secret.
func loginFailed(c *echo.Context, tmpl *template.Template, cfg config.Config, msg string, cause error) error {
	c.Logger().Warn(msg,
		logevent.KeyEvent, logevent.LoginFailed,
		logevent.KeyClientID, cfg.ClientID,
		logevent.KeyError, cause)
	return render(c, tmpl, http.StatusBadGateway, dto.HomePage{
		AppName: cfg.AppName,
		Issuer:  cfg.SSOIssuer,
		Error:   msg + ": " + cause.Error(),
	})
}

func setCookie(c *echo.Context, cfg config.Config, value string, maxAge int) {
	c.SetCookie(&http.Cookie{
		Name:     cfg.CookieName,
		Value:    value,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode, // Lax: the cookie still comes back on the redirect from the SSO
	})
}

type errorString string

func (e errorString) Error() string { return string(e) }
