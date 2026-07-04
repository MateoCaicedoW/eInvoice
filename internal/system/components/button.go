package components

import (
	g "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

func PrimaryButton(text string, attrs ...g.Node) g.Node {
	return Button(append([]g.Node{
		Class("bg-blue-600 text-white px-4 py-2 rounded hover:bg-blue-700 cursor-pointer"),
		Type("submit"),
		g.Text(text),
	}, attrs...)...)
}

func DangerButton(text string, attrs ...g.Node) g.Node {
	return Button(append([]g.Node{
		Class("bg-red-600 text-white px-4 py-2 rounded hover:bg-red-700 cursor-pointer"),
		Type("button"),
		g.Text(text),
	}, attrs...)...)
}

func SecondaryButton(text string, attrs ...g.Node) g.Node {
	return Button(append([]g.Node{
		Class("bg-gray-200 text-gray-700 px-4 py-2 rounded hover:bg-gray-300 cursor-pointer"),
		Type("button"),
		g.Text(text),
	}, attrs...)...)
}

func LinkButton(href, text string) g.Node {
	return A(Href(href),
		Class("inline-block bg-blue-600 text-white px-4 py-2 rounded hover:bg-blue-700"),
		g.Text(text),
	)
}
