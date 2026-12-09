package main

import (
	"fmt"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"tap/internal/client"
	"tap/internal/protocol"
)

// widgets can only change on the ui goroutine
var uiDo = fyne.Do

type game struct {
	window fyne.Window
	client *client.Client

	roomTitle *widget.Label
	roomText  *widget.Label
	exits     *fyne.Container
	people    *widget.Label
	actions   *fyne.Container // talk / take buttons

	lastRoom    string
	logNextLook bool

	log       *widget.TextGrid
	logLines  []string
	logScroll *container.Scroll
}

const maxLogLines = 500

func (g *game) gameScreen() fyne.CanvasObject {
	g.roomTitle = widget.NewLabelWithStyle("...", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	g.roomText = widget.NewLabel("")
	g.roomText.Wrapping = fyne.TextWrapWord
	g.exits = container.NewGridWrap(fyne.NewSize(90, 36))
	g.people = widget.NewLabel("")
	g.people.Wrapping = fyne.TextWrapWord
	g.actions = container.NewVBox()

	refresh := widget.NewButton("Regarder (LOOK)", func() { g.send("LOOK") })
	inventory := widget.NewButton("Inventaire", func() { g.send("INVENTORY") })
	who := widget.NewButton("Qui est là ? (WHO)", func() { g.send("WHO") })

	room := container.NewVBox(
		g.roomTitle, g.roomText,
		widget.NewSeparator(), widget.NewLabel("Sorties"), g.exits,
		widget.NewSeparator(), g.people, g.actions,
		widget.NewSeparator(), refresh, inventory, who,
	)

	g.log = widget.NewTextGrid()
	g.logScroll = container.NewVScroll(g.log)

	cmd := widget.NewEntry()
	cmd.SetPlaceHolder("Commande, ex. TAKE herbs")
	sendCmd := func() {
		if g.send(cmd.Text) {
			cmd.SetText("")
		}
	}
	cmd.OnSubmitted = func(string) { sendCmd() }

	scope := widget.NewSelect([]string{"ROOM", "GLOBAL", "GROUP"}, nil)
	scope.SetSelected("ROOM")
	chat := widget.NewEntry()
	chat.SetPlaceHolder("Message")
	sendChat := func() {
		if strings.TrimSpace(chat.Text) != "" && g.send("CHAT "+scope.Selected+" "+chat.Text) {
			chat.SetText("")
		}
	}
	chat.OnSubmitted = func(string) { sendChat() }

	bottom := container.NewVBox(
		container.NewBorder(nil, nil, nil, widget.NewButton("Envoyer", sendCmd), cmd),
		container.NewBorder(nil, nil, scope, widget.NewButton("Dire", sendChat), chat),
	)

	split := container.NewHSplit(container.NewVScroll(room), g.logScroll)
	split.Offset = 0.32
	return container.NewBorder(nil, bottom, nil, nil, split)
}

func (g *game) send(line string) bool {
	cmd, err := g.client.Send(line)
	if err != nil {
		g.addLog("! " + friendlyError(err))
		return false
	}
	if cmd.Verb != "" {
		g.addLog("> " + cmd.String())
	}
	if cmd.Verb == protocol.VerbLook {
		g.logNextLook = true
	}
	return true
}

// look without writing it in the log
func (g *game) refresh() {
	g.client.SendCommand(protocol.Command{Verb: protocol.VerbLook})
}

func (g *game) listen() {
	for u := range g.client.Updates() {
		u := u
		uiDo(func() { g.handle(u) })
	}
	uiDo(func() { g.addLog("* Connexion fermée par le serveur.") })
}

// what each server line changes on screen
func (g *game) handle(u client.Update) {
	switch {
	case u.Raw != "":
		g.addLog("? " + u.Raw)

	case u.IsReplyTo(protocol.VerbConnect), u.IsReplyTo(protocol.VerbMove):
		g.addLog(describeOK(u.Msg))
		g.refresh()

	case u.IsReplyTo(protocol.VerbLook):
		if room, ok := client.DecodeRoom(u.Msg); ok {
			// only log it if asked or if we moved
			if g.logNextLook || room.Name() != g.lastRoom {
				g.addLog(describeRoom(room))
			}
			g.logNextLook = false
			g.lastRoom = room.Name()
			g.showRoom(room)
			return
		}
		g.addLog(describeOK(u.Msg))

	case u.Msg.Kind == protocol.KindErr:
		g.addLog(fmt.Sprintf("! %s (%s)", u.Msg.Payload, u.Msg.Code))

	case u.Msg.Kind == protocol.KindEvent:
		g.addLog(describeEvent(u.Msg))
		if u.Msg.Event == protocol.EventPresence {
			g.refresh()
		}

	default:
		g.addLog(describeOK(u.Msg))
	}
}

func (g *game) showRoom(r client.Room) {
	g.roomTitle.SetText(r.Name())
	g.roomText.SetText(r.Description())

	g.exits.RemoveAll()
	for _, dir := range r.Directions() {
		dir := dir
		g.exits.Add(widget.NewButton(dir, func() { g.send("MOVE " + dir) }))
	}
	g.exits.Refresh()

	g.people.SetText("Joueurs : " + strings.Join(r.Players, ", "))

	g.actions.RemoveAll()
	// server accepts the short name (guard)
	for _, npc := range r.NPCs {
		short := strings.TrimPrefix(npc, "npc.")
		g.actions.Add(widget.NewButton("Parler à "+short, func() { g.send("TALK " + short) }))
	}
	for _, item := range r.Items {
		short := strings.TrimPrefix(item, "item.")
		g.actions.Add(widget.NewButton("Prendre "+short, func() { g.send("TAKE " + short) }))
	}
	g.actions.Refresh()
}

func (g *game) addLog(line string) {
	g.logLines = append(g.logLines, strings.Split(line, "\n")...)
	if len(g.logLines) > maxLogLines {
		g.logLines = g.logLines[len(g.logLines)-maxLogLines:]
	}
	g.log.SetText(strings.Join(g.logLines, "\n"))
	g.logScroll.ScrollToBottom()
}

func (g *game) disconnect() {
	if g.client != nil {
		g.client.Close()
	}
}
