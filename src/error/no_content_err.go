package error

// NoContentError 接口无响应错误
type NoContentError struct{}

func (e *NoContentError) Error() string {
	return "no content"
}
