// Package logevent holds the log event names and field keys of the sample app.
package logevent

// Field keys.
const (
	KeyEvent    = "event"
	KeyApp      = "app"
	KeyError    = "error"
	KeyClientID = "client_id"
	KeySub      = "sub"
)

// Events.
const (
	LoginStarted   = "app_login_started"
	LoginSucceeded = "app_login_succeeded"
	LoginFailed    = "app_login_failed"
	Logout         = "app_logout"
)
