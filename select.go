package pui

import "github.com/charmbracelet/huh"

func NewSelectField(opts []string) *huh.MultiSelect[string] {
	sel := huh.NewMultiSelect[string]().
		Options(huh.NewOptions(opts...)...).
		Title("select")
	return sel
}
