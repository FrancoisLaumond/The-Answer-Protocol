package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
)

func main() {
	a := app.NewWithID("tap.gui")
	w := a.NewWindow("TAP")
	w.Resize(fyne.NewSize(900, 600))

	g := &game{window: w}
	w.SetContent(g.loginScreen())
	// sends QUIT
	w.SetOnClosed(g.disconnect)
	w.ShowAndRun()
}
