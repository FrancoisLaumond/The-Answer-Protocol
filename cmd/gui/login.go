package main

import (
	"errors"
	"strings"
	"unicode"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"tap/internal/client"
	"tap/internal/protocol"
)

func (g *game) loginScreen() fyne.CanvasObject {
	addr := widget.NewEntry()
	addr.SetText("localhost:4242")
	name := widget.NewEntry()
	name.SetPlaceHolder("alice")

	var join *widget.Button
	join = widget.NewButton("Jouer", func() {
		join.Disable()
		// dont freeze the window while connecting
		go g.connect(addr.Text, name.Text, func() { join.Enable() })
	})
	join.Importance = widget.HighImportance
	name.OnSubmitted = func(string) { join.OnTapped() }

	form := container.NewVBox(
		widget.NewLabelWithStyle("TAP", fyne.TextAlignCenter, fyne.TextStyle{Bold: true}),
		widget.NewLabel("Serveur"), addr,
		widget.NewLabel("Nom du joueur"), name,
		join,
	)
	return container.NewCenter(container.NewGridWrap(fyne.NewSize(320, form.MinSize().Height), form))
}

func (g *game) connect(addr, name string, reenable func()) {
	fail := func(err error) {
		uiDo(func() {
			dialog.ShowError(err, g.window)
			reenable()
		})
	}

	// the grey "alice" is just a placeholder
	name = strings.TrimSpace(name)
	switch {
	case name == "":
		fail(errors.New("Écris un nom de joueur avant de cliquer sur Jouer."))
		return
	case strings.ContainsFunc(name, unicode.IsSpace):
		fail(errors.New("Le nom doit être un seul mot, sans espace (ex. morgane)."))
		return
	}
	cmd, err := protocol.Parse("CONNECT " + name)
	if err != nil {
		fail(errors.New("Nom invalide : 1 à 16 lettres, chiffres, _ ou -."))
		return
	}
	c, err := client.Dial(addr)
	if err != nil {
		fail(err)
		return
	}
	if err := c.SendCommand(cmd); err != nil {
		c.Close()
		fail(err)
		return
	}
	g.client = c
	uiDo(func() { g.window.SetContent(g.gameScreen()) })
	go g.listen()
}
