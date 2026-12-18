package main

import (
	"encoding/json"
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
)

var characterImages = map[string]string{
	"PionBlanc":    "client_gui/assets/portraits/PionBlanc.png",
	"DameBlanche":  "client_gui/assets/portraits/DameBlanche.png",
	"RoiNoir":      "client_gui/assets/portraits/RoiNoir.png",
	"FouBlanc":     "client_gui/assets/portraits/FouBlanc.png",
	"CavalierNoir": "client_gui/assets/portraits/CavalierNoir.png",
	"TourNoire":    "client_gui/assets/portraits/TourNoire.png",
}

type whoPlayerInfo struct {
	Name      string `json:"name"`
	Character string `json:"character"`
}

func fetchRoomPlayers() ([]whoPlayerInfo, error) {
	lines, err := netClient.SendCommand("WHO")
	if err != nil || len(lines) == 0 {
		return nil, err
	}
	var who struct {
		Room   []whoPlayerInfo `json:"room"`
		Server int             `json:"server"`
	}
	if err := json.Unmarshal([]byte(lines[0]), &who); err != nil {
		return nil, err
	}
	return who.Room, nil
}

func buildPlayerCard(info playerInfo) fyne.CanvasObject {
	var n_player Player
	n_player.Name = info.Name
	n_player.CURRENT_HP = info.HP
	n_player.Character = info.Character
	n_player.ATK = info.ATK
	n_player.COIN = info.COIN
	n_player.BOMB = info.BOMB
	n_player.KEY = info.KEY
	pv := NewPlayerView(&n_player)
	return pv.Container
}

func refreshRoomPlayers(leftContainer *fyne.Container, infos []playerInfo) {
	if len(infos) > 4 {
		infos = infos[:4]
	}

	leftContainer.RemoveAll()
	// Fond noir de toute la colonne : il masque les anciennes cases
	// dessinées dans backgroundv4.png, dont l'espacement (4 px) ne
	// correspond plus à celui des cartes (playerCardGap).
	// Il couvre la bande de gauche jusqu'en bas de la fenêtre, pour
	// qu'aucun morceau d'ancienne case ne dépasse sous la 4e carte.
	// Largeur 428 max : au-delà, il masque la barre gauche du
	// rectangle MAP dessiné dans le fond (x=446).
	columnBg := canvas.NewRectangle(color.Black)
	columnBg.Resize(fyne.NewSize(428, 900))
	columnBg.Move(fyne.NewPos(-16, 0))
	leftContainer.Add(columnBg)
	// Toujours 4 cases, espacées de playerCardGap : une carte par joueur
	// présent, pièce centrée dans sa case de la même façon quel que soit
	// le nombre de joueurs, et une case vide pour chaque emplacement libre.
	for i := 0; i < 4; i++ {
		var card fyne.CanvasObject
		if i < len(infos) {
			card = buildPlayerCard(infos[i])
		} else {
			empty := canvas.NewRectangle(color.Black)
			empty.StrokeColor = color.White
			empty.StrokeWidth = 2
			empty.CornerRadius = 6
			card = empty
		}
		card.Resize(fyne.NewSize(playerCardWidth, playerCardHeight))
		card.Move(fyne.NewPos(0, float32(playerCardsTop+i*playerCardPitch)))
		leftContainer.Add(card)
	}
	leftContainer.Refresh()
}
