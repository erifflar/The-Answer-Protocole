package main

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

func royalText(text string, size float32, bold bool, color color.Color) *canvas.Text {
	t := canvas.NewText(text, color)
	t.TextSize = size
	t.Alignment = fyne.TextAlignCenter
	t.TextStyle = fyne.TextStyle{Bold: bold}
	return t
}

func buildHomeScreen(onConnect func(username string, characterListJSON string)) fyne.CanvasObject {
	bg := canvas.NewImageFromFile("client_gui/assets/title_screen_chess.png")
	bg.FillMode = canvas.ImageFillStretch

	gold := color.NRGBA{R: 0xd4, G: 0xaf, B: 0x37, A: 0xff}
	ivory := color.NRGBA{R: 0xf5, G: 0xf0, B: 0xe6, A: 0xff}

	title := royalText("ÉCHEC & DAMNATION", 56, true, gold)
	subtitle := royalText("La partie commence dans les catacombes", 22, false, ivory)

	titleBlock := container.NewVBox(title, subtitle)

	widthSpacer := canvas.NewRectangle(color.Transparent)
	widthSpacer.SetMinSize(fyne.NewSize(420, 1))

	nameEntry := widget.NewEntry()
	nameEntry.SetPlaceHolder("Pseudo")

	ipEntry := widget.NewEntry()
	ipEntry.SetText("localhost")

	portEntry := widget.NewEntry()
	portEntry.SetText("9090")

	status := widget.NewLabel("")

	connectBtn := widget.NewButton("ENTRER DANS LA PARTIE", func() {
		if nameEntry.Text == "" {
			status.SetText("Choisis un pseudo avant de te connecter.")
			return
		}
		status.SetText("Connexion en cours...")

		lines, err := doConnect(ipEntry.Text, portEntry.Text, nameEntry.Text)
		if err != nil {
			status.SetText("Erreur : " + err.Error())
			return
		}

		if len(lines) < 2 {
			status.SetText("Réponse serveur incomplète")
			return
		}

		onConnect(nameEntry.Text, lines[1])
	})
	connectBtn.Importance = widget.HighImportance

	form := container.NewVBox(
		widthSpacer,
		nameEntry,
		ipEntry,
		portEntry,
		connectBtn,
		status,
	)

	topPush := canvas.NewRectangle(color.Transparent)
	topPush.SetMinSize(fyne.NewSize(1, 180))

	overlay := container.NewVBox(
		topPush,
		titleBlock,
		container.NewHBox(layout.NewSpacer(), form, layout.NewSpacer()),
		layout.NewSpacer(),
	)

	return container.NewStack(bg, overlay)
}
