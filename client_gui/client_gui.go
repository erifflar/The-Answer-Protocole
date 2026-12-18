package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"image/color"
	"io"
	"os"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

var player Player
var players Players
var selfPlayerView *PlayerView
var actions *fyne.Container
var inventory *fyne.Container
var combat *fyne.Container
var log *fyne.Container
var log_text *widget.Label
var quests Quests
var rooms Rooms
var rooms_map Rooms
var visitedRooms = make(map[string]bool)
var err error

func load_quests(file_path string) (Quests, error) {
	var q Quests
	file, err := os.Open(file_path)
	if err != nil {
		return Quests{Quest: nil}, errors.New(err.Error())
	}
	defer file.Close()

	byteValue, err := io.ReadAll(file)
	if err != nil {
		return Quests{Quest: nil}, errors.New(err.Error())
	}
	err = json.Unmarshal(byteValue, &q)
	if err != nil {
		return Quests{Quest: nil}, errors.New(err.Error())
	}
	return q, nil
}

var playerViews []*PlayerView
var minimapContainer fyne.CanvasObject

func fill_rooms(filepath string) (Rooms, error) {
	var r Rooms
	file, err := os.Open(filepath)
	if err != nil {
		return Rooms{Rooms: nil}, errors.New(err.Error())
	}
	defer file.Close()

	byteValue, err := io.ReadAll(file)
	if err != nil {
		return Rooms{Rooms: nil}, errors.New(err.Error())
	}
	err = json.Unmarshal(byteValue, &r)
	if err != nil {
		return Rooms{Rooms: nil}, errors.New(err.Error())
	}
	return r, nil
}

var mapContentHolder *fyne.Container
var mapDraggableWidget *draggable

func refreshMiniMap() {
	gridObj, size := buildMiniMap(rooms_map, player.Zone, visitedRooms)
	mapContentHolder.RemoveAll()
	mapContentHolder.Add(gridObj)
	mapContentHolder.Refresh()

	mapDraggableWidget.Resize(size)
	mapDraggableWidget.Move(mapDraggableWidget.clamp(mapDraggableWidget.Position()))
}

func read_character_file(filepath string, start_zone string) (Players, error) {
	var charac []Player
	file, err := os.Open(filepath)
	if err != nil {
		return Players{Player: nil}, errors.New(err.Error())
	}
	defer file.Close()

	byteValue, err := io.ReadAll(file)
	if err != nil {
		return Players{Player: nil}, errors.New(err.Error())
	}
	err = json.Unmarshal(byteValue, &charac)
	if err != nil {
		return Players{Player: nil}, errors.New(err.Error())
	}
	for i := range charac {
		charac[i].Zone = start_zone
		charac[i].Character = charac[i].Name
	}
	return Players{Player: charac}, nil
}

// Dimensions des cartes joueurs. La bordure de chaque carte est dessinée
// par le code (voir NewPlayerView), donc l'espacement entre cartes ne
// dépend plus des cases dessinées dans backgroundv4.png. Les 4 cartes
// remplissent la hauteur de la fenêtre (première à y=53, dernière qui
// se termine à y=881), avec 12 px entre deux cartes, et le contenu
// garde une marge de 10 px en haut et en bas pour ne pas toucher les
// bordures.
const (
	playerCardWidth  = 412
	playerCardHeight = 198
	playerCardGap    = 12 // espace entre deux cartes
	playerCardPitch  = playerCardHeight + playerCardGap
	playerCardsTop   = 8 // marge au-dessus de la première carte
)

// CREATION D'UN OBJET PLAYER POUR CONTAINER
func NewPlayerView(p *Player) *PlayerView {
	portrait := canvas.NewImageFromFile(characterImages[p.Character])
	portrait.FillMode = canvas.ImageFillContain
	portrait.ScaleMode = canvas.ImageScaleSmooth
	// Zone de la pièce : moitié gauche de la carte, image centrée dedans
	// (ImageFillContain centre l'image dans cette zone).
	portrait.SetMinSize(fyne.NewSize(214, 178))
	portraitBox := container.NewGridWrap(fyne.NewSize(214, 178), portrait)

	pv := &PlayerView{
		Player:   p,
		Portrait: portrait,
		Name:     widget.NewLabel(""),
		HP:       widget.NewLabel(""),
		ATK:      widget.NewLabel(""),
		Coin:     widget.NewLabel(""),
		Bomb:     widget.NewLabel(""),
		Key:      widget.NewLabel(""),
	}

	// Sans Bombs : les 4 lignes restantes se répartissent sur toute la
	// hauteur et restent centrées dans la case.
	infoColumn := container.NewVBox(pv.Name, pv.HP, pv.ATK, pv.Coin)
	infoBox := container.NewGridWrap(fyne.NewSize(182, 178), infoColumn)
	row := container.NewHBox(portraitBox, infoBox)
	// Centre le contenu (178 px de haut) dans la carte (198 px) :
	// la pièce et le texte restent à l'intérieur des bordures.
	centered := container.NewCenter(row)
	// Bordure de la carte dessinée par le code, par-dessus les anciennes
	// cases du fond : c'est elle qui suit l'espacement entre cartes.
	cardBg := canvas.NewRectangle(color.Black)
	cardBg.StrokeColor = color.White
	cardBg.StrokeWidth = 2
	cardBg.CornerRadius = 6
	card := container.NewStack(cardBg, centered)
	pv.Container = container.NewGridWrap(fyne.NewSize(playerCardWidth, playerCardHeight), card)
	pv.Refresh()
	return pv
}

// FONCTION RESERVEE AUX OBJETS PlayerView
func (pv *PlayerView) Refresh() {
	p := pv.Player

	pv.Portrait.File = characterImages[p.Character]
	pv.Portrait.Refresh()

	pv.Name.SetText(p.Name)
	pv.HP.SetText(fmt.Sprintf("HP : %d", p.CURRENT_HP))
	pv.ATK.SetText(fmt.Sprintf("ATK : %.1f", p.ATK))
	pv.Coin.SetText(fmt.Sprintf("Coins : %d", p.COIN))
	// pv.Bomb.SetText(fmt.Sprintf("Bombs : %d", p.BOMB))
}

func findPlayerTemplate(name string) Player {
	for _, p := range players.Player {
		if p.Name == name {
			return p
		}
	}
	return players.Player[0]
}

// LE MAIN
func main() {
	a := app.NewWithID("gleubeuskeufeu")
	a.Settings().SetTheme(&tapTheme{})
	w := a.NewWindow("Échec & Damnation")
	w.Resize(fyne.NewSize(1600, 900))
	w.SetFixedSize(true)

	home := buildHomeScreen(func(username string, characterListJSON string) {
		charSelect := buildCharacterSelectScreen(username, characterListJSON, func(character string) {
			lines, err := netClient.SendCommand("CHOOSE " + character)
			if err != nil || len(lines) == 0 {
				println("ERREUR : ", err)
				return
			}
			startGame(w, username, character)
		})
		w.SetContent(charSelect)
	})

	w.SetContent(home)
	w.Show()
	a.Run()
}

var mapScrollGlobal *container.Scroll

func startGame(w fyne.Window, username string, character string) {
	actions = container.NewVBox()
	inventory = container.NewVBox()
	combat = container.NewVBox()
	log = container.NewVBox()
	log_text = widget.NewLabel("")
	log_text.Wrapping = fyne.TextWrapWord
	quests, err = load_quests("data/quests.json")
	if err != nil {
		return
	}
	rooms, err = fill_rooms("data/world_map.json")
	if err != nil {
		return
	}
	var errChar error
	players, errChar = read_character_file("data/Characters.json", "")
	if errChar != nil {
		log_text.SetText("Erreur chargement personnages: " + errChar.Error())
	}

	player = findPlayerTemplate(character)
	player.Name = username
	selfPlayerView = NewPlayerView(&player)

	views := []*PlayerView{
		NewPlayerView(&players.Player[0]),
		NewPlayerView(&players.Player[1]),
		NewPlayerView(&players.Player[2]),
		NewPlayerView(&players.Player[3]),
	}
	playerViews = views
	chatTab := buildChatTab()
	groupTab := buildGroupTab()
	go listenChatEvents()

	leftColumn := set_left_container()
	leftColumnGlobal = leftColumn
	rightColumn := set_right_container(views, chatTab, groupTab)

	// Tailles fixes des blocs
	// Colonne joueurs : 4 cartes espacées de playerCardGap, avec une
	// marge en haut et en bas. Le fond noir de la colonne (dessiné dans
	// refreshRoomPlayers) masque les anciennes cases de backgroundv4.png.
	leftW := float32(playerCardWidth)
	leftH := float32(playerCardsTop + 4*playerCardHeight + 3*playerCardGap + playerCardsTop)
	centerW, centerH := float32(557), float32(900)
	// Colonne de droite : de y=23 à y=885, comme les cases du fond.
	// (963 la faisait dépasser de la fenêtre de 900 px : le champ
	// message et le bouton QUIT sortaient de leurs cases.)
	rightW, rightH := float32(554), float32(862)

	mapContentHolder = container.NewStack()
	mapDraggableWidget = newDraggable(mapContentHolder, fyne.NewSize(centerW, centerH))
	minimapContainer = container.NewWithoutLayout(mapDraggableWidget)

	refreshRoomState(false)

	mapDraggableWidget.Move(fyne.NewPos(
		(centerW-mapDraggableWidget.Size().Width)/2,
		(centerH-mapDraggableWidget.Size().Height)/2,
	))

	bg := canvas.NewImageFromFile("client_gui/assets/backgroundv4.png")
	bg.FillMode = canvas.ImageFillStretch

	leftBlock := fixedSize(fyne.NewSize(leftW, leftH), leftColumn)
	centerBlock := fixedSize(fyne.NewSize(centerW, centerH), minimapContainer)
	rightBlock := fixedSize(fyne.NewSize(rightW, rightH), rightColumn)

	// Colonne joueurs : x aligné sur les anciennes cases du fond,
	// y juste sous le titre "Player" (première carte à y=53)
	left_xoffset := float32(16)
	left_yoffset := float32(45)
	leftBlock.Resize(fyne.NewSize(leftW, leftH))
	leftBlock.Move(fyne.NewPos(left_xoffset, left_yoffset))

	center_xoffset := left_xoffset + leftW
	center_yoffset := float32(0)
	centerBlock.Resize(fyne.NewSize(centerW, centerH))
	centerBlock.Move(fyne.NewPos(center_xoffset, center_yoffset))

	right_xOffset := float32(998)
	right_yOffset := float32(23)
	rightBlock.Resize(fyne.NewSize(rightW, rightH))
	rightBlock.Move(fyne.NewPos(right_xOffset, right_yOffset))

	gameLayout := container.NewWithoutLayout(leftBlock, centerBlock, rightBlock)

	content := container.NewStack(bg, gameLayout)
	w.SetContent(content)
}
