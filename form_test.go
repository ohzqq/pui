package pui

import (
	"strings"
	"testing"

	qt "github.com/frankban/quicktest"
	"github.com/samber/lo"
)

func TestForm(t *testing.T) {
	c := qt.New(t)
	form := NewForm(
		WithOptions(testWantNames...),
	)
	err := form.Run()
	if err != nil {
		c.Assert(err, qt.ErrorIs, ErrActionCancelled)
		return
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
		WithExec(exec),
	)

	err := form.Run()
	if err != nil {
		c.Assert(err, qt.ErrorIs, ErrActionCancelled)
		return
	}
}

func TestSel(t *testing.T) {
	c := qt.New(t)
	form := NewForm()
	opts := []string{"one poot", "two toot", "three moot"}
	exec := func(sels []string) error {
		var sb strings.Builder
		for _, sel := range sels {
			sb.WriteString(sel)
			sb.WriteString(" > ")
			sb.WriteString(lo.KebabCase(sel))
			sb.WriteString("\n")
		}
		println(sb.String())
		return nil
	}
	err := form.Select(opts, exec)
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
	err := form.Select(opts, exec, desc)
	if err != nil {
		c.Assert(err, qt.ErrorIs, ErrActionCancelled)
		return
	}
	c.Assert(err, qt.IsNil)
}
