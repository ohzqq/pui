package pui

import (
	"testing"

	qt "github.com/frankban/quicktest"
)

func TestFormSelMulti(t *testing.T) {
	c := qt.New(t)
	form := NewForm()
	sels, err := form.Select(testBadNames)
	if err != nil {
		c.Assert(err, qt.ErrorIs, ErrActionCancelled)
	}
	for _, sel := range sels {
		c.Assert(testBadNames, qt.Contains, sel)
	}
}

var (
	testSelExec = func(sels []string) error {
		for _, sel := range sels {
			println(sel)
		}
		return nil
	}
)

func TestFormSelMultiExec(t *testing.T) {
	c := qt.New(t)
	form := NewForm()
	sels, err := form.Select(testBadNames,
		WithSelectionExec(testSelExec),
	)
	if err != nil {
		c.Assert(err, qt.ErrorIs, ErrActionCancelled)
	}
	for _, sel := range sels {
		c.Assert(testBadNames, qt.Contains, sel)
	}
}

func TestFormSelMultiConfirmExec(t *testing.T) {
	c := qt.New(t)
	form := NewForm()
	sels, err := form.Select(testBadNames,
		WithSelectionExec(testSelExec),
	)
	if err != nil {
		c.Assert(err, qt.ErrorIs, ErrActionCancelled)
	}
	for _, sel := range sels {
		c.Assert(testBadNames, qt.Contains, sel)
	}
}

func TestFormSelSingle(t *testing.T) {
	c := qt.New(t)
	form := NewForm(WithSingle())
	sels, err := form.Select(testBadNames)
	if err != nil {
		c.Assert(err, qt.ErrorIs, ErrActionCancelled)
	}
	for _, sel := range sels {
		c.Assert(testBadNames, qt.Contains, sel)
	}
}
