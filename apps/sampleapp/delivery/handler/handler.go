package handler

import (
	"SSO/apps/sampleapp/config"
	"SSO/apps/sampleapp/delivery/dto"
	"SSO/apps/sampleapp/logevent"
	"SSO/apps/sampleapp/services/login"
	"html/template"
	"net/http"
	"time"

	"github.com/labstack/echo/v5"
)

func HomeHandler(loginSvc *login.LoginSvc, cfg config.Config, tmpl *template.Template) echo.HandlerFunc {
	return func(c *echo.Context) error {
		page := dto.HomePage{AppName: cfg.AppName, Issuer: cfg.SSOIssuer}
		if cookie, err := c.Cookie(cfg.CookieName); err == nil {
			if s, errCurrent := loginSvc.Current(cookie.Value); errCurrent == nil {
				page.Sub = s.Sub
				page.Items = s.Items
			}
		}
		return render(c, tmpl, http.StatusOK, page)
	}
}

// LoginHandler starts the flow: GET /login → redirect to the SSO /authorize.
func LoginHandler(loginSvc *login.LoginSvc, cfg config.Config, tmpl *template.Template) echo.HandlerFunc {
	return func(c *echo.Context) error {
		redirectURL, pending, err := loginSvc.StartLogin()
		if err != nil {
			return loginFailed(c, tmpl, cfg, "login could not start", err)
		}
		setCookie(c, cfg, pending.ID, int(time.Until(pending.ExpiresAt).Seconds()))
		c.Logger().Info("redirect to sso",
			logevent.KeyEvent, logevent.LoginStarted,
			logevent.KeyClientID, cfg.ClientID)
		return c.Redirect(http.StatusFound, redirectURL)
	}
}

// CallbackHandler finishes the flow: GET /callback?code=…&state=…
func CallbackHandler(loginSvc *login.LoginSvc, cfg config.Config, tmpl *template.Template) echo.HandlerFunc {
	return func(c *echo.Context) error {
		if ssoErr := c.QueryParam("error"); ssoErr != "" {
			return loginFailed(c, tmpl, cfg, "the SSO returned an error", errorString(ssoErr))
		}
		cookie, err := c.Cookie(cfg.CookieName)
		if err != nil {
			return loginFailed(c, tmpl, cfg, "no pending login (cookie missing)", err)
		}
		loggedIn, err := loginSvc.FinishLogin(cookie.Value, c.QueryParam("state"), c.QueryParam("code"))
		if err != nil {
			return loginFailed(c, tmpl, cfg, "login failed", err)
		}
		setCookie(c, cfg, loggedIn.ID, int(cfg.SessionTTL.Seconds()))
		c.Logger().Info("logged in with sso",
			logevent.KeyEvent, logevent.LoginSucceeded,
			logevent.KeySub, loggedIn.Sub)
		return c.Redirect(http.StatusSeeOther, "/")
	}
}

// AddItemHandler is the app's own feature; the SSO is not involved.
func AddItemHandler(loginSvc *login.LoginSvc, cfg config.Config) echo.HandlerFunc {
	return func(c *echo.Context) error {
		var req dto.ItemRequest
		if err := c.Bind(&req); err != nil {
			return err
		}
		if cookie, err := c.Cookie(cfg.CookieName); err == nil {
			_ = loginSvc.AddItem(cookie.Value, req.Text) // not logged in → nothing to add
		}
		return c.Redirect(http.StatusSeeOther, "/")
	}
}

// LogoutHandler leaves THIS app only; the SSO session stays (full logout is step 7).
func LogoutHandler(loginSvc *login.LoginSvc, cfg config.Config) echo.HandlerFunc {
	return func(c *echo.Context) error {
		if cookie, err := c.Cookie(cfg.CookieName); err == nil {
			if errLogout := loginSvc.Logout(cookie.Value); errLogout != nil {
				return errLogout
			}
		}
		setCookie(c, cfg, "", -1)
		c.Logger().Info("logged out of the app", logevent.KeyEvent, logevent.Logout)
		return c.Redirect(http.StatusSeeOther, "/")
	}
}
