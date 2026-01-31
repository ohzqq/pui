package pui

import (
	"fmt"
	"testing"

	qt "github.com/frankban/quicktest"
	"github.com/samber/lo"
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
	sels, err := form.Select(testBadNames)
	if err != nil {
		c.Assert(err, qt.ErrorIs, ErrActionCancelled)
	}
	for _, sel := range sels {
		c.Assert(testBadNames, qt.Contains, sel)
	}
	out := make([]string, len(sels))
	selsFunc := func() []string {
		for i, sel := range sels {
			out[i] = fmt.Sprintf("%s > %s\n", sel, lo.SnakeCase(sel))
		}
		return out
	}
	exec := func() error {
		println("do action")
		return nil
	}
	err = form.ConfirmSelections(selsFunc,
		exec,
		WithConfirmTitle("title"),
	)
	c.Assert(err, qt.IsNil)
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
