package components

import (
	g "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

type Column struct {
	Header string
	Width  string
	Render func(any) g.Node
}

func DataTable(columns []Column, data []any, emptyText string) g.Node {
	if len(data) == 0 {
		return Div(Class("text-center py-8 text-gray-500"), g.Text(emptyText))
	}

	return Div(Class("overflow-x-auto"),
		Table(Class("min-w-full bg-white border border-gray-200"),
			THead(
				Tr(
					g.Map(columns, func(c Column) g.Node {
						return Th(Class("px-4 py-2 border-b text-left text-sm font-medium text-gray-600"), g.Text(c.Header))
					})...,
				),
			),
			TBody(
				g.Map(data, func(item any) g.Node {
					return Tr(
						g.Map(columns, func(c Column) g.Node {
							return Td(Class("px-4 py-2 border-b text-sm"), c.Render(item))
						})...,
					)
				})...,
			),
		),
	)
}
