package pui

import (
	"github.com/charmbracelet/huh"
)

type ConfirmField struct {
	field     *huh.Confirm
	title     string
	titleFunc func() string
	descFunc  func() string
	hasDesc   bool
	selsFunc  func() []huh.Option[string]
	execFunc  func() error
	Value     bool
	hasSels   bool
	opts      []string
}

type ConfirmOpt func(*ConfirmField)

type ConfirmDesc func() string

func NewConfirm() *ConfirmField {
	c := &ConfirmField{
		opts:      []string{},
		titleFunc: NewTitleFunc("execute?"),
	}
	c.field = huh.NewConfirm().
		Value(&c.Value).
		Affirmative("execute").
		Negative("cancel")
	return c
}
