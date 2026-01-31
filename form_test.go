package pui

import (
	"errors"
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
	sels, err := MultiSelect(testBadNames)
	if err != nil {
		c.Assert(err, qt.ErrorIs, ErrActionCancelled)
	}
	for _, sel := range sels {
		c.Assert(testBadNames, qt.Contains, sel)
	}
}

func TestFormSelMultiConfirmExec(t *testing.T) {
	c := qt.New(t)
	sels, err := MultiSelect(testBadNames)
	if err != nil {
		c.Assert(err, qt.ErrorIs, ErrActionCancelled)
		if errors.Is(err, ErrActionCancelled) {
			return
		}
	}
	for _, sel := range sels {
		c.Assert(testBadNames, qt.Contains, sel)
	}
	out := make([]string, len(sels))
	for i, sel := range sels {
		out[i] = fmt.Sprintf("%s > %s\n", sel, lo.SnakeCase(sel))
	}
	exec := func() error {
		println("do action")
		return nil
	}
	ok, err := ConfirmSelections(out,
		WithConfirmTitle("title"),
	)
	if err != nil {
		if errors.Is(err, ErrActionCancelled) || errors.Is(err, ErrNoSelection) {
			return
		}
	}
	if ok {
		err = exec()
		c.Assert(err, qt.IsNil)
	}
}

func TestFormSelSingle(t *testing.T) {
	c := qt.New(t)
	sels, err := Select(testBadNames,
		WithSelectTitle("poot"),
		WithSelectDesc("toot"),
	)
	if err != nil {
		c.Assert(err, qt.ErrorIs, ErrActionCancelled)
	}
	for _, sel := range sels {
		c.Assert(testBadNames, qt.Contains, sel)
	}
}
