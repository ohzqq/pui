package yyutils

import (
	"strings"
	"testing"

	qt "github.com/frankban/quicktest"
	"github.com/samber/lo"
)

func TestConfirm(t *testing.T) {
	c := qt.New(t)
	form := NewForm()
	desc := func() string { return "description " }
	exec := func() error {
		println("do action")
		return nil
	}
	err := form.Confirm(desc, exec)
	if err != nil {
		c.Assert(err, qt.ErrorIs, ErrActionCancelled)
		return
	}
	c.Assert(err, qt.IsNil)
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
	desc := func(sels []string) Desc {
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
