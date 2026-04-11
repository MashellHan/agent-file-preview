package ui

type keyBinding struct {
	key  string
	desc string
}

var globalKeys = []keyBinding{
	{"j/k", "navigate"},
	{"tab", "switch pane"},
	{"enter", "preview"},
	{"o", "open"},
	{"c", "copy path"},
	{"y", "copy content"},
	{"x", "untrack"},
	{"s", "sort"},
	{"d", "dir tree"},
	{"/", "filter"},
	{"r", "refresh"},
	{"q", "quit"},
}

var previewKeys = []keyBinding{
	{"j/k", "scroll"},
	{"g/G", "top/bottom"},
	{"tab", "switch pane"},
	{"q", "quit"},
}
