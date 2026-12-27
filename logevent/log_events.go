// Package logevent holds every log event name and log field key used in the project,
// so a typo is a compile error instead of a silently broken dashboard or alert.
package logevent

// Field keys.
const (
	KeyEvent     = "event"
	KeyInstance  = "instance"
	KeyRequestID = "request_id"
	KeyUserID    = "user_id"
	KeyUsername  = "username"
	KeyBackend   = "backend"
	KeyError     = "error"
	C
	KeyClientID = "client_id"
)

// Events — SSO.
const (
	LoginSucceeded          = "login_succeeded"
	LoginFailed             = "login_failed"
	Logout                  = "logout"
	SessionNotFound         = "session_not_found"
	SessionUserMissing      = "session_user_missing"
	SeedUserIDEmpty         = "seed_user_id_empty"
	SeedClientEmpty         = "seed_client_id_empty"
	SessionValidationFailed = "session_validation_failed"
	SendResponseFailed      = "send_response_failed"
	AuthorizationFailed     = "authorization_failed"
	ValidationFailed        = "validation_failed"
	UnsafeReturnUri         = "unsafe_return_uri"
	GenerateTempCodeFailed  = "generate_temp_code_failed"
	GenerateJWTFailed       = "generate_jwt_failed"
)

// Events — load balancer.
const (
	BackendDown = "backend_down"
	BackendUp   = "backend_up"
	ProxyError  = "proxy_error"
)
