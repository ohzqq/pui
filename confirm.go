package pui

import (
	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/huh"
)

type Confirm struct {
	titleFunc func() string
	wrapTitle bool
	descFunc  func() string
	wrapDesc  bool
	val       *bool
	pagerView bool
	desc      table.Model
	confirm   *huh.Form
}

type ConfirmOpt func(*Confirm)

type ConfirmDesc func() string

func NewConfirm(opts ...ConfirmOpt) *Confirm {
	c := &Confirm{}
	c.setOpts(opts...)
	if c.titleFunc == nil {
		c.titleFunc = NewTitle("execute?")
	}
	if c.descFunc == nil {
		c.descFunc = NewDesc("")
	}
	return c
}

//func (m *Confirm) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
//  var cmd tea.Cmd
//  var cmds []tea.Cmd
//  switch msg := msg.(type) {
//  case tea.KeyMsg:
//    switch msg.String() {
//    case "ctrl+c", "q":
//      return m, tea.Quit
//    case "tab":
//      m.pagerView = !m.pagerView
//    }
//    switch m.pagerView {
//    // update whichever model is focused
//    case true:
//      m.spinner, cmd = m.desc.Update(msg)
//      cmds = append(cmds, cmd)
//    default:
//      m.timer, cmd = m.timer.Update(msg)
//      cmds = append(cmds, cmd)
//    }
//  }
//  return m, tea.Batch(cmds...)
//}

//func (m mainModel) View() string {
//  var s string
//  model := m.currentFocusedModel()
//  if m.state == timerView {
//    s += lipgloss.JoinHorizontal(lipgloss.Top, focusedModelStyle.Render(fmt.Sprintf("%4s", m.timer.View())), modelStyle.Render(m.spinner.View()))
//  } else {
//    s += lipgloss.JoinHorizontal(lipgloss.Top, modelStyle.Render(fmt.Sprintf("%4s", m.timer.View())), focusedModelStyle.Render(m.spinner.View()))
//  }
//  s += helpStyle.Render(fmt.Sprintf("\ntab: focus next • n: new %s • q: exit\n", model))
//  return s
//}

func (c *Confirm) setOpts(opts ...ConfirmOpt) *Confirm {
	for _, opt := range opts {
		opt(c)
	}
	return c
}

func (c *Confirm) NewField(val *bool, opts ...ConfirmOpt) huh.Field {
	c.setOpts(opts...)
	return huh.NewConfirm().
		TitleFunc(c.titleFunc, nil).
		Value(val).
		DescriptionFunc(c.descFunc, nil).
		Affirmative("yes").
		Negative("no")
}

//func (c *Confirm) NewForm(val *bool, opts ...confirmOpt) huh.Form {
//}

func NewConfirmField(desc ConfirmDesc, val *bool) huh.Field {
	c := huh.NewConfirm().
		Title("perform op?").
		Value(val).
		DescriptionFunc(desc, nil).
		Affirmative("execute").
		Negative("cancel").
		WithTheme(theme)
	return c
}

func WithTitle(fn func() string) ConfirmOpt {
	return func(c *Confirm) {
		c.titleFunc = fn
	}
}

func WithDesc(fn func() string) ConfirmOpt {
	return func(c *Confirm) {
		c.descFunc = fn
	}
}
