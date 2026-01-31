package pui

import (
	"fmt"
	"strings"
	"testing"

	qt "github.com/frankban/quicktest"
	"github.com/samber/lo"
)

func TestFormSel(t *testing.T) {
	c := qt.New(t)
	form := NewForm(
		WithOptions(testWantNames...),
	)
	err := form.Run()
	if err != nil {
		c.Assert(err, qt.ErrorIs, ErrActionCancelled)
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
	exec := func(name string) error {
		println(lo.SnakeCase(name))
		return nil
	}

	desc := func() []string {
		tr := make([]string, len(testBadNames))
		for i, name := range testBadNames {
			tr[i] = fmt.Sprintf("%s > %s\n", name, lo.SnakeCase(name))
		}
		return tr
	}

	c := qt.New(t)
	form := NewForm(
		WithOptions(testBadNames...),
		WithExec(exec),
		WithConfirmation(WithSelectionsFunc(desc)),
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
	err := form.Select(opts, exec, desc)
	if err != nil {
		c.Assert(err, qt.ErrorIs, ErrActionCancelled)
		return
	}
	c.Assert(err, qt.IsNil)
}
