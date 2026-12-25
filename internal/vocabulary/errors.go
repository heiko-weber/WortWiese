package vocabulary

import "fmt"

type LoadError struct {
	Path  string
	Field string
	Line  int
	Err   error
}

func (e *LoadError) Error() string {
	location := fmt.Sprintf("file %q", e.Path)
	if e.Line > 0 {
		location += fmt.Sprintf(", line %d", e.Line)
	}
	if e.Field != "" {
		location += fmt.Sprintf(", field %q", e.Field)
	}
	if e.Err != nil {
		location += ": " + e.Err.Error()
	}
	return location
}

func (e *LoadError) Unwrap() error {
	return e.Err
}
