// Package login runs the app side of the Authorization Code flow. It only
// orders the steps; every call to the SSO lives in services/oauth (your part).
package login

import (
	"SSO/apps/sampleapp/config"
	"SSO/apps/sampleapp/services/oauth"
	"SSO/apps/sampleapp/session"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// pendingTTL is how long a started login may take (SSO login page included).
const pendingTTL = 10 * time.Minute

type LoginSvc struct {
	cfg        config.Config
	sessions   session.Store
	httpClient *http.Client
}

func NewLoginService(cfg config.Config, sessions session.Store) *LoginSvc {
	return &LoginSvc{
		cfg:        cfg,
		sessions:   sessions,
		httpClient: &http.Client{Timeout: 5 * time.Second},
	}
}

// StartLogin creates a pending session holding a fresh state and nonce and
// returns the SSO /authorize URL to redirect the browser to.
func (l *LoginSvc) StartLogin() (redirectURL string, pending session.Session, err error) {
	disc, err := oauth.FetchDiscovery(l.httpClient, l.cfg.SSOIssuer)
	if err != nil {
		return "", session.Session{}, fmt.Errorf("discovery: %w", err)
	}
	state, err := oauth.RandomString()
	if err != nil {
		return "", session.Session{}, fmt.Errorf("state: %w", err)
	}
	nonce, err := oauth.RandomString()
	if err != nil {
		return "", session.Session{}, fmt.Errorf("nonce: %w", err)
	}
	redirectURL, err = oauth.BuildAuthorizeURL(disc.AuthorizationEndpoint, l.cfg.ClientID, l.cfg.RedirectURI, l.cfg.Scope, state, nonce)
	if err != nil {
		return "", session.Session{}, fmt.Errorf("authorize url: %w", err)
	}

	pending, err = session.NewSession(pendingTTL)
	if err != nil {
		return "", session.Session{}, fmt.Errorf("new session: %w", err)
	}
	pending.State = state
	pending.Nonce = nonce
	if err := l.sessions.Create(pending); err != nil {
		return "", session.Session{}, fmt.Errorf("store session: %w", err)
	}
	return redirectURL, pending, nil
}

// FinishLogin handles the callback: state check, code exchange, ID Token
// check. On success the pending session is replaced by a NEW logged-in one.
func (l *LoginSvc) FinishLogin(pendingID, state, code string) (session.Session, error) {
	pending, err := l.sessions.Get(pendingID)
	if err != nil {
		return session.Session{}, fmt.Errorf("pending session: %w", err)
	}
	if err := oauth.CheckState(pending.State, state); err != nil {
		return session.Session{}, fmt.Errorf("state: %w", err)
	}
	disc, err := oauth.FetchDiscovery(l.httpClient, l.cfg.SSOIssuer)
	if err != nil {
		return session.Session{}, fmt.Errorf("discovery: %w", err)
	}
	tokens, err := oauth.ExchangeCode(l.httpClient, disc.TokenEndpoint, l.cfg.ClientID, l.cfg.ClientSecret, code, l.cfg.RedirectURI)
	if err != nil {
		return session.Session{}, fmt.Errorf("exchange code: %w", err)
	}
	keys, err := oauth.FetchJWKS(l.httpClient, disc.JWKSURI)
	if err != nil {
		return session.Session{}, fmt.Errorf("jwks: %w", err)
	}
	claims, err := oauth.VerifyIDToken(tokens.IDToken, keys, l.cfg.SSOIssuer, l.cfg.ClientID, pending.Nonce, time.Now())
	if err != nil {
		return session.Session{}, fmt.Errorf("id token: %w", err)
	}

	// never keep the pre-login session id after login
	if err := l.sessions.Delete(pendingID); err != nil {
		return session.Session{}, fmt.Errorf("delete pending session: %w", err)
	}
	loggedIn, err := session.NewSession(l.cfg.SessionTTL)
	if err != nil {
		return session.Session{}, fmt.Errorf("new session: %w", err)
	}
	loggedIn.Sub = claims.Sub
	if err := l.sessions.Create(loggedIn); err != nil {
		return session.Session{}, fmt.Errorf("store session: %w", err)
	}
	return loggedIn, nil
}

// Current returns the logged-in session for id, or session.ErrNotFound.
func (l *LoginSvc) Current(id string) (session.Session, error) {
	s, err := l.sessions.Get(id)
	if err != nil {
		return session.Session{}, err
	}
	if s.Sub == "" {
		return session.Session{}, session.ErrNotFound
	}
	return s, nil
}

// AddItem stores one item for the logged-in user (the app's own feature, no SSO).
func (l *LoginSvc) AddItem(id, text string) error {
	s, err := l.Current(id)
	if err != nil {
		return err
	}
	if text = strings.TrimSpace(text); text == "" {
		return nil
	}
	s.Items = append(s.Items, text)
	return l.sessions.Save(s)
}

// Logout ends the session of THIS app only; the SSO session stays (full logout is step 7).
func (l *LoginSvc) Logout(id string) error {
	return l.sessions.Delete(id)
}
