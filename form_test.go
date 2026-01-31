package pui

import (
	"strings"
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
	form := NewForm(
		WithSelectionExec(testSelExec),
	)
	sels, err := form.Select(testBadNames)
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

func TestFormConfirm(t *testing.T) {
	c := qt.New(t)
	form := NewForm(
		WithOptions(testWantNames...),
		WithConfirmation(),
	)
	err := form.Run()
	if err != nil {
		c.Assert(err, qt.ErrorIs, ErrActionCancelled)
		return
	}
}

func TestFormConfirmExec(t *testing.T) {
	exec := func() error {
		println("do something")
		return nil
	}

	c := qt.New(t)
	form := NewForm(
		WithOptions(testWantNames...),
		WithConfirmation(),
		WithConfirmExec(exec),
	)

	err := form.Run()
	if err != nil {
		c.Assert(err, qt.ErrorIs, ErrActionCancelled)
		return
	}
}

func TestSel(t *testing.T) {
	c := qt.New(t)
	form := NewSelectForm()
	form.Options([]string{"one poot", "two toot", "three moot"})
	_, err := form.Run()
	if err != nil {
		c.Assert(err, qt.ErrorIs, ErrActionCancelled)
		return
	}
	c.Assert(err, qt.IsNil)
}

func TestConfirmSel(t *testing.T) {
	c := qt.New(t)
	form := NewForm()
	opts := []string{"one poot", "two toot", "three moot"}
	exec := func(sels []string) error {
		println("do something")
		return nil
	}
	desc := func(sels []string) ConfirmDesc {
		var sb strings.Builder
		for _, sel := range sels {
			sb.WriteString(sel)
			sb.WriteString(" > ")
			sb.WriteString(lo.KebabCase(sel))
			sb.WriteString("\n")
		}
		return sb.String
	}
	err := form.selz(opts, exec, desc)
	if err != nil {
		c.Assert(err, qt.ErrorIs, ErrActionCancelled)
		return
	}
	c.Assert(err, qt.IsNil)
}
