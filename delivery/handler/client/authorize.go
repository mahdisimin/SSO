package client

import (
	"SSO/apperr"
	"SSO/config"
	"SSO/delivery/dto"
	"SSO/delivery/handler/auth"
	"SSO/delivery/httperr"
	"SSO/logevent"
	authSvc "SSO/services/auth"
	"SSO/services/client"
	"SSO/services/code"
	"SSO/services/token"
	"bytes"
	"cmp"
	"errors"
	"html/template"
	"net/http"
	"net/url"
	"time"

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

func AuthorizeClientHandler(clnSvc *client.ClnSvc, authSvc *authSvc.AuthService, codeSvc *code.CodeSvc, tmpl *template.Template, cfg config.Config) echo.HandlerFunc {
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
			if errTmp := tmpl.ExecuteTemplate(&buf, "error.html", dto.ErrorPage{
				Error: "Invalid application requested to login please try again with valid client",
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
		cookieIns, errCookie := c.Cookie(auth.CookieName)
		if errCookie != nil {
			c.Logger().Warn("invalid session",
				logevent.KeyEvent, logevent.AuthorizationFailed,
				logevent.KeyError, errCookie)

			q := url.Values{}

			q.Set("return_to", c.Request().URL.RequestURI())
			return c.Redirect(http.StatusFound, "/login?"+q.Encode())
		}
		sessionID := cookieIns.Value
		userIns, errCheckSSession := authSvc.CheckSession(sessionID)
		if errCheckSSession != nil {
			errKind := apperr.KindOf(errCheckSSession)
			if errKind == apperr.KindUnauthorized {
				c.Logger().Warn("invalid session",
					logevent.KeyEvent, logevent.AuthorizationFailed,
					logevent.KeyError, errKind)
				q := url.Values{}

				q.Set("return_to", c.Request().URL.RequestURI())
				return c.Redirect(http.StatusFound, "/login?"+q.Encode())

			}
			c.Logger().Error("Internal server error",
				logevent.KeyEvent, logevent.AuthorizationFailed,
				logevent.KeyError, errCheckSSession)
			return errCheckSSession
		}
		keyCode, ErrSaveCode := codeSvc.SaveCode(userIns.ID, req.ClientID, req.RedirectURI, req.Scope, req.Nonce, time.Now().Add(cfg.CodeTTL))
		if ErrSaveCode != nil {
			c.Logger().Error("Internal server error",
				logevent.KeyEvent, logevent.GenerateTempCodeFailed,
				logevent.KeyError, ErrSaveCode)
			return ErrSaveCode
		}
		urlIns, errPars := url.Parse(req.RedirectURI)
		if errPars != nil {
			return errPars
		}
		q := urlIns.Query()
		q.Set("code", keyCode)
		if req.State != "" {
			q.Set("state", req.State)
		}
		urlIns.RawQuery = q.Encode()
		urlString := urlIns.String()
		return c.Redirect(http.StatusFound, urlString)
	}
}

func AuthenticateClientHandler(clnSvc *client.ClnSvc, codeSvc *code.CodeSvc, tokenSvc *token.TokenSvc) echo.HandlerFunc {
	return func(c *echo.Context) error {
		clientIDForm := c.FormValue("client_id")
		secretForm := c.FormValue("client_secret")
		grantType := c.FormValue("grant_type")
		codeStr := c.FormValue("code")
		redirectUri := c.FormValue("redirect_uri")
		c.Response().Header().Set("Cache-Control", "no-store")
		c.Response().Header().Set("Pragma", "no-cache")

		clientIDBasic, secretBasic, ok := c.Request().BasicAuth()
		if ok && clientIDForm != "" {
			oAuthErr := svcErrToOathErr(client.ErrInvalidRequest)
			c.Logger().Warn(
				"both basic auth and body of request was filled for client id and secret",
				logevent.KeyEvent, logevent.AuthorizationFailed,
				logevent.KeyError, client.ErrInvalidRequest,
				logevent.KeyClientID, clientIDForm)
			return c.JSON(httperr.StatusOf(apperr.KindOf(client.ErrInvalidRequest)), map[string]string{"error": oAuthErr})
		}
		if !ok && clientIDForm == "" {
			oAuthErr := svcErrToOathErr(client.ErrInvalidClient)
			c.Logger().Warn(
				"both basic auth and body of request was empty for client id and secret",
				logevent.KeyEvent, logevent.AuthorizationFailed,
				logevent.KeyError, client.ErrInvalidClient,
				logevent.KeyClientID, clientIDForm)
			return c.JSON(httperr.StatusOf(apperr.KindOf(client.ErrInvalidClient)), map[string]string{"error": oAuthErr})
		}
		clientID := cmp.Or(clientIDBasic, clientIDForm)
		secret := cmp.Or(secretBasic, secretForm)
		_, errAuth := clnSvc.AuthenticateClient(clientID, secret)
		if errAuth != nil {
			if clientID == clientIDBasic {
				c.Response().Header().Set("WWW-Authenticate", "Basic realm=\"sso\"")
			}
			oAuthErr := svcErrToOathErr(errAuth)
			c.Logger().Warn(
				"error on authenticate client",
				logevent.KeyEvent, logevent.AuthorizationFailed,
				logevent.KeyError, client.ErrInvalidClient,
				logevent.KeyClientID, clientID)
			return c.JSON(httperr.StatusOf(apperr.KindOf(errAuth)), map[string]string{"error": oAuthErr})
		}
		if grantType != "authorization_code" {
			oAuthErr := svcErrToOathErr(client.ErrUnsupportedGrantType)
			c.Logger().Warn(
				"grant type not supported",
				logevent.KeyEvent, logevent.AuthorizationFailed,
				logevent.KeyError, client.ErrUnsupportedGrantType,
				logevent.KeyClientID, clientID)
			return c.JSON(httperr.StatusOf(apperr.KindOf(client.ErrUnsupportedGrantType)), map[string]string{"error": oAuthErr})
		}
		codeIns, errExchange := codeSvc.Exchange(codeStr, clientID, redirectUri)
		if errExchange != nil {
			c.Logger().Warn(
				"error on exchange code",
				logevent.KeyEvent, logevent.AuthorizationFailed,
				logevent.KeyError, errExchange,
				logevent.KeyClientID, clientID)
			return c.JSON(httperr.StatusOf(apperr.KindOf(errExchange)), map[string]string{"error": svcErrToOathErr(errExchange)})
		}
		idToken, accessToken, errIssue := tokenSvc.Issue(codeIns)
		if errIssue != nil {
			c.Logger().Error(
				"login failed",
				logevent.KeyEvent, logevent.GenerateJWTFailed,
				logevent.KeyError, errIssue,
				logevent.KeyClientID, clientID)
			errOauth := svcErrToOathErr(errIssue)
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": errOauth})
		}
		return c.JSON(http.StatusOK, map[string]any{
			"id_token":     idToken,
			"access_token": accessToken,
			"token_type":   "Bearer",
			"expires_in":   int64(tokenSvc.TTL.Seconds())})
	}
}

func svcErrToOathErr(Err error) string {
	switch {
	case errors.Is(Err, client.ErrUnsupportedResponseType):
		return "unsupported_response_type"
	case errors.Is(Err, client.ErrInvalidScope):
		return "invalid_scope"
	case errors.Is(Err, client.ErrInvalidRequest):
		return "invalid_request"
	case errors.Is(Err, client.ErrInvalidClient):
		return "invalid_client"
	case errors.Is(Err, client.ErrUnsupportedGrantType):
		return "unsupported_grant_type"
	case errors.Is(Err, code.ErrInvalidGrant):
		return "invalid_grant"
	default:
		return "server_error"
	}

}
