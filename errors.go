package unixodbc

type Error interface {
	State() string
	ErrorCode() int
	Message() string
	Error() string
}
