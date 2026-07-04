package components

import (
	"fmt"

	g "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

func InputField(name, label, value, placeholder string, attrs ...g.Node) g.Node {
	return Div(Class("mb-4"),
		Label(For(name), Class("block text-sm font-medium text-gray-700 mb-1"),
			g.Text(label),
		),
		Input(append([]g.Node{
			Type("text"),
			ID(name),
			Name(name),
			Value(value),
			Class("w-full border border-gray-300 rounded px-3 py-2 focus:outline-none focus:ring-2 focus:ring-blue-500"),
			Placeholder(placeholder),
		}, attrs...)...),
	)
}

func InputNumber(name, label string, value float64, attrs ...g.Node) g.Node {
	return InputField(name, label, fmt.Sprintf("%.2f", value), "0.00",
		append([]g.Node{Type("text"), g.Attr("inputmode", "decimal")}, attrs...)...,
	)
}

type SelectOption struct {
	Value string
	Label string
}

func SelectField(name, label, value string, options []SelectOption, attrs ...g.Node) g.Node {
	selectNodes := []g.Node{
		ID(name), Name(name),
		Class("w-full border border-gray-300 rounded px-3 py-2 focus:outline-none focus:ring-2 focus:ring-blue-500"),
	}
	selectNodes = append(selectNodes, attrs...)

	for _, o := range options {
		if o.Value == value {
			selectNodes = append(selectNodes, Option(Value(o.Value), Selected(), g.Text(o.Label)))
		} else {
			selectNodes = append(selectNodes, Option(Value(o.Value), g.Text(o.Label)))
		}
	}

	return Div(Class("mb-4"),
		Label(For(name), Class("block text-sm font-medium text-gray-700 mb-1"),
			g.Text(label),
		),
		Select(selectNodes...),
	)
}
