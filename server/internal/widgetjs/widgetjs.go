// Package widgetjs carries the built widget. Build it before the server with
// "pnpm run build" in widget/.
package widgetjs

import "embed"

//go:embed all:dist
var dist embed.FS

// Script returns the widget, or nil if it was not built.
func Script() []byte {
	b, err := dist.ReadFile("dist/widget.js")
	if err != nil {
		return nil
	}
	return b
}
