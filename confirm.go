package pui

import "github.com/charmbracelet/huh"

func NewConfirmField(desc Desc, val *bool) huh.Field {
	c := huh.NewConfirm().
		Title("perform op?").
		Value(val).
		DescriptionFunc(desc, nil).
		Affirmative("execute").
		Negative("cancel").
		WithTheme(theme)
	return c
}
