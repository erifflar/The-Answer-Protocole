package main

import (
	"encoding/json"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
)

type characterOption struct {
	Name  string
	Image string
}

var characterOptions = []characterOption{
	{Name: "PionBlanc", Image: "client_gui/assets/portraits/PionBlanc.png"},
	{Name: "DameBlanche", Image: "client_gui/assets/portraits/DameBlanche.png"},
	{Name: "RoiNoir", Image: "client_gui/assets/portraits/RoiNoir.png"},
	{Name: "FouBlanc", Image: "client_gui/assets/portraits/FouBlanc.png"},
	{Name: "CavalierNoir", Image: "client_gui/assets/portraits/CavalierNoir.png"},
	{Name: "TourNoire", Image: "client_gui/assets/portraits/TourNoire.png"},
}

func buildCharacterSelectScreen(username string, characterListJSON string, onChoose func(character string)) fyne.CanvasObject {
	var names []string
	if err := json.Unmarshal([]byte(characterListJSON), &names); err != nil {
		names = []string{"PionBlanc"}
	}

	title := canvas.NewText("Choisis ton personnage, "+username, theme.Color(theme.ColorNameForeground))
	title.TextSize = 32
	title.Alignment = fyne.TextAlignCenter
	title.TextStyle = fyne.TextStyle{Bold: true}

	imageFor := func(name string) string {
		return "client_gui/assets/portraits/" + name + ".png"
	}

	var cards []fyne.CanvasObject
	for _, name := range names {
		name := name
		tapImg := newTappableImage(imageFor(name), fyne.NewSize(220, 220), func() {
			onChoose(name)
		})
		cards = append(cards, tapImg)
	}

	grid := container.NewGridWithColumns(3, cards...)

	content := container.NewVBox(
		layout.NewSpacer(),
		title,
		grid,
		layout.NewSpacer(),
	)

	return container.NewCenter(content)
}
