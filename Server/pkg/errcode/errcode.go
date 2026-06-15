package errcode

const (
	Success = 0

	ErrorParamInvalid      = 40000
	ErrorUnauthorized      = 40100
	ErrorTokenExpired      = 40101
	ErrorTokenInvalid      = 40102
	ErrorForbidden         = 40300
	ErrorNotFound          = 40400
	ErrorConflict          = 40900
	ErrorInternal          = 50000
	ErrorDatabaseOperation = 50001
)

var messages = map[int]string{
	Success:                "success",
	ErrorParamInvalid:      "invalid parameter",
	ErrorUnauthorized:      "unauthorized",
	ErrorTokenExpired:      "token expired",
	ErrorTokenInvalid:      "invalid token",
	ErrorForbidden:         "forbidden",
	ErrorNotFound:          "not found",
	ErrorConflict:          "resource conflict",
	ErrorInternal:          "internal server error",
	ErrorDatabaseOperation: "database operation failed",
}

func Message(code int) string {
	if msg, ok := messages[code]; ok {
		return msg
	}
	return "unknown error"
}
