package appresult

import "encoding/json"

var (
	ErrMissingParam   = NewAppError(nil, "missing param", "SE-00001")
	ErrNotFound       = NewAppError(nil, "not found", "SE-00002")
	ErrInternalServer = NewAppError(nil, "internal server error", "SE-00003")
	ErrNotAcceptable  = NewAppError(nil, "Not acceptable", "SE-00004")

	ErrUnauthorized = NewAppError(nil, "unauthorized", "")
)

type AppError struct {
	Status  bool   `json:"status"`
	Err     error  `json:"-"`
	Message string `json:"message,omitempty"`
	Code    string `json:"code,omitempty"`
}

func (e *AppError) Error() string {
	return e.Message
}

func (e *AppError) Marshal() []byte {
	marshal, err := json.Marshal(e)
	if err != nil {
		return nil
	}
	return marshal
}

func NewAppError(err error, message, code string) *AppError {
	return &AppError{
		Status:  false,
		Err:     err,
		Message: message,
		Code:    code,
	}
}

func systemError(err error) *AppError {
	return NewAppError(err, "dogry yaz", "SE-000")
}
