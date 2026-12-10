package service

// HTTPError is a client-facing failure with an HTTP status.
type HTTPError struct {
	Status  int
	Message string
}

func (e *HTTPError) Error() string { return e.Message }

func E(status int, msg string) *HTTPError { return &HTTPError{Status: status, Message: msg} }

func BadRequest(msg string) error    { return E(400, msg) }
func Unauthorized(msg string) error  { return E(401, msg) }
func Forbidden(msg string) error     { return E(403, msg) }
func NotFound(msg string) error      { return E(404, msg) }
func Conflict(msg string) error      { return E(409, msg) }
func Unprocessable(msg string) error { return E(422, msg) }
