package model

type ValidationError struct{ Field string }

func (err *ValidationError) Error() string { return "invalid field: " + err.Field }
func (err *ValidationError) Unwrap() error { return ErrInvalidInput }
