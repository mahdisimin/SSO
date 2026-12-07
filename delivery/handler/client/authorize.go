package client

import (
	"SSO/apperr"
	"SSO/delivery/dto"
	"SSO/delivery/httperr"
	"SSO/logevent"
	"SSO/services/client"
	"bytes"
	"errors"
	"html/template"
	"net/http"
	"net/url"

	"github.com/labstack/echo/v5"
)

type AuthorizeRequest struct {
	ResponseType string `query:"response_type"`
	ClientID     string `query:"client_id"`
	RedirectURI  string `query:"redirect_uri"`
	State        string `query:"state"`
	Scope        string `query:"scope"`
	Nonce        string `query:"nonce"`
}

func ClientAuthorizeHandler(clnSvc *client.ClnSvc, tmpl *template.Template) echo.HandlerFunc {
	return func(c *echo.Context) error {
		var req AuthorizeRequest
		if err := c.Bind(&req); err != nil {
			return err
		}
		if errAuth := clnSvc.Authorize(req.ClientID, req.RedirectURI); errAuth != nil {
			var buf bytes.Buffer
			status := httperr.StatusOf(apperr.KindOf(errAuth))
			c.Logger().Warn("invalid client",
				logevent.KeyEvent, logevent.AuthorizationFailed,
				logevent.KeyError, errAuth)
			if errTmp := tmpl.ExecuteTemplate(&buf, "login.html", dto.LoginPage{
				Username: "",
				Error:    errAuth.Error(),
			}); errTmp != nil {
				return errTmp
			}
			return c.HTML(status, buf.String())
		}
		if errValidate := clnSvc.ValidateReq(req.ResponseType, req.Scope); errValidate != nil {
			OauthErr := svcErrToOathErr(errValidate)
			urlIns, errPars := url.Parse(req.RedirectURI)
			if errPars != nil {
				return errPars
			}
			q := urlIns.Query()
			q.Set("error", OauthErr)
			q.Set("error_description", errValidate.Error())
			if req.State != "" {
				q.Set("state", req.State)
			}
			urlIns.RawQuery = q.Encode()
			urlString := urlIns.String()
			c.Logger().Warn("invalid request",
				logevent.KeyEvent, logevent.ValidationFailed,
				logevent.KeyError, errValidate)
			return c.Redirect(http.StatusFound, urlString)
		}
		return c.HTML(http.StatusOK, "mmad")
	}
}

func svcErrToOathErr(svcErr error) string {
	switch {
	case errors.Is(svcErr, client.ErrInvalidRequest):
		return "invalid_request"
	case errors.Is(svcErr, client.ErrUnsupportedResponseType):
		return "unsupported_response_type"
	case errors.Is(svcErr, client.ErrInvalidScope):
		return "invalid_scope"
	default:
		return "server_error"
	}

}
