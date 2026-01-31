package pui

import (
	"testing"

	"github.com/charmbracelet/huh"
	qt "github.com/frankban/quicktest"
)

var (
	testBadNames = []string{
		"testdata/iAm#Aba,dName.pdf",
		"testdata/iAm A bad Name1.pdf",
		"testdata/IAm,ABad@Name2.pdf",
		"testdata/IAm.ABad.Name3.pdf",
	}
	testWantNames = []string{
		"testdata/i_am_aba_d_name.pdf",
		"testdata/i_am_a_bad_name_1.pdf",
		"testdata/i_am_a_bad_name_2.pdf",
		"testdata/i_am_a_bad_name_3.pdf",
	}
	testDirNames = []string{
		"testdata/i_am_aba_d_name/i_am_aba_d_name.pdf",
		"testdata/i_am_a_bad_name_1/i_am_a_bad_name_1.pdf",
		"testdata/i_am_a_bad_name_2/i_am_a_bad_name_2.pdf",
		"testdata/i_am_a_bad_name_3/i_am_a_bad_name_3.pdf",
	}
)

func TestConfirmForm(t *testing.T) {
	c := qt.New(t)
	form := NewForm()
	desc := func() string { return "description " }
	exec := func() error {
		println("do action")
		return nil
	}
	err := form.Confirm(exec,
		WithConfirmationDesc(desc),
		WithConfirmTitle("title"),
	)
	if err != nil {
		c.Assert(err, qt.ErrorIs, ErrActionCancelled)
		return
	}
	c.Assert(err, qt.IsNil)
}

func TestNewConfirm(t *testing.T) {
	t.SkipNow()
	c := qt.New(t)
	form := NewForm()
	desc := func() string { return "description " }
	exec := func() error {
		println("do action")
		return nil
	}
	err := form.confz(desc, exec)
	if err != nil {
		c.Assert(err, qt.ErrorIs, ErrActionCancelled)
		return
	}
	c.Assert(err, qt.IsNil)
}

func TestConfirmModel(t *testing.T) {
	c := qt.New(t)
	exec := func() error {
		println("do action")
		return nil
	}
	conf := NewConfirm(
		//WithDesc(NewDesc("this isa desc")),
		WithSelections(testHuhOpts),
	)
	err := conf.Run(exec)
	if err != nil {
		c.Assert(err, qt.ErrorIs, ErrActionCancelled)
	}
}

func testHuhOpts() []huh.Option[string] {
	return huh.NewOptions(testWantNames...)
}
