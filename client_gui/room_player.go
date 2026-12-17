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
	gap := float32(60)
	for i, info := range infos {
		leftContainer.Add(buildPlayerCard(info))
		if i < len(infos)-1 {
			spacer := canvas.NewRectangle(color.Transparent)
			spacer.SetMinSize(fyne.NewSize(1, gap))
			leftContainer.Add(spacer)
		}
	}
	leftContainer.Refresh()
}
