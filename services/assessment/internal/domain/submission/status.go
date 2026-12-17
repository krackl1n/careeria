package submission

type Status string

const (
	Pending          Status = "PENDING"
	Running          Status = "RUNNING"
	Passed           Status = "PASSED"
	Failed           Status = "FAILED"
	CompilationError Status = "COMPILATION_ERROR"
	Timeout          Status = "TIMEOUT"
)

func (v Status) Valid() bool {
	switch v {
	case Pending, Running, Passed, Failed, CompilationError, Timeout:
		return true
	default:
		return false
	}
}

func (v Status) Terminal() bool {
	return v == Passed || v == Failed || v == CompilationError || v == Timeout
}
