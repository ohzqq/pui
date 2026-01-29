package pui

import (
	"testing"

	qt "github.com/frankban/quicktest"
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

func TestNewConfirm(t *testing.T) {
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
