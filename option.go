package pui

import "github.com/charmbracelet/huh"

type Option func(f *Form)

func WithOptions(opts ...string) Option {
	return func(f *Form) {
		f.sel.opts = opts
	}
}

func WithConfirmDescFunc(desc func() string) Option {
	return func(f *Form) {
		f.confirm.field.DescriptionFunc(desc, nil)
	}
}

func WithConfirmDesc(desc string) Option {
	return func(f *Form) {
		f.confirm.field.DescriptionFunc(WrapFormString(desc))
	}
}

func WithConfirmTitle(title string) Option {
	return func(f *Form) {
		f.confirm.field.TitleFunc(WrapFormString(title))
	}
}

func WithSelectTitle(title string) Option {
	return func(f *Form) {
		f.sel.one.TitleFunc(WrapFormString(title))
		f.sel.multi.TitleFunc(WrapFormString(title))
	}
}

func WithSelectDescFunc(desc func() string) Option {
	return func(f *Form) {
		f.sel.one.DescriptionFunc(desc, nil)
		f.sel.multi.DescriptionFunc(desc, nil)
	}
}

func WithSelectDesc(desc string) Option {
	return func(f *Form) {
		f.sel.one.DescriptionFunc(WrapFormString(desc))
		f.sel.multi.DescriptionFunc(WrapFormString(desc))
	}
}

func WithSingleSelection() Option {
	return func(form *Form) {
		form.sel.single = true
	}
}

func WithTheme(theme *huh.Theme) Option {
	return func(form *Form) {
		form.theme = theme
	}
}
