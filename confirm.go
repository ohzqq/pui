package pui

import (
	"github.com/charmbracelet/huh"
)

type ConfirmField struct {
	field *huh.Confirm
	Value bool
	opts  []string
}

func NewConfirmField() *ConfirmField {
	c := &ConfirmField{
		opts: []string{},
	}
	c.field = huh.NewConfirm().
		Value(&c.Value).
		Affirmative("execute").
		Negative("cancel")
	return c
}
