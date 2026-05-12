package main

import (
	"math/rand"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const (
	screenWidth  = 1280
	screenHeight = 720

	tileSize     = 32
	playerSpeed  = 180.0
	interactDist = 42.0
)

type GameMode int

const (
	ModeMainMenu GameMode = iota
	ModeWorld
	ModeInventory
	ModeShop
	ModeForge
	ModeBattle
	ModeWarpTravel
)

type TileType int

const (
	TileVoid TileType = iota
	TileSand
	TileMetal
	TileWall
	TileEnergy
	TileCrystal
	TileDanger
	TilePad
	TileRoad
)

type GameModeQuest int

const (
	QuestMeetSol GameModeQuest = iota
	QuestGatherCrystals
	QuestUnlockCanyon
	QuestBeatAlpha
	QuestEnterRuins
	QuestBeatCoreGuardian
	QuestReturnSol
	QuestCompleted
)

type Warp struct {
	X             int
	Y             int
	TargetMap     string
	TargetX       int
	TargetY       int
	Label         string
	RequiredQuest GameModeQuest
	LockText      string
}

type NPC struct {
	Name      string
	Role      string
	X         float32
	Y         float32
	Color     rl.Color
	Dialogues []string
	ShopID    string
	BossID    string
	Disabled  bool
}

type Enemy struct {
	Name           string
	HP             int
	MaxHP          int
	Attack         int
	Defense        int
	Gold           int
	RewardCrystals int
	RewardMinerals int
	BossID         string
}

type CrystalNode struct {
	X       int
	Y       int
	Active  bool
	Respawn float32
}

type GameMap struct {
	Name         string
	Width        int
	Height       int
	Tiles        [][]TileType
	Warps        []Warp
	NPCs         []NPC
	Message      string
	DangerZones  map[[2]int]bool
	CrystalNodes map[[2]int]*CrystalNode
}

type Player struct {
	X              float32
	Y              float32
	W              float32
	H              float32
	FacingX        float32
	FacingY        float32
	Name           string
	Class          string
	Gold           int
	Fuel           int
	HP             int
	MaxHP          int
	Attack         int
	Defense        int
	Potions        int
	Cristaux       int
	Minerais       int
	WeaponLevel    int
	ArmorLevel     int
	ExtractorLevel int
	World          string
}

type TravelSequence struct {
	SourceMap     string
	TargetMap     string
	SourcePortalX float32
	SourcePortalY float32
	TargetPortalX float32
	TargetPortalY float32
	TargetPlayerX float32
	TargetPlayerY float32
	Phase         int
	Timer         float32
	Total         float32
	Stars         []rl.Vector2
}

type Game struct {
	Mode          GameMode
	Maps          map[string]*GameMap
	CurrentMap    *GameMap
	Player        Player
	Enemy         Enemy
	Camera        rl.Camera2D
	Interaction   string
	BottomMessage string
	Rng           *rand.Rand
	MenuIndex     int
	Time          float32
	Travel        TravelSequence
	CurrentShopID string
	CurrentVendor string
	QuestStage    GameModeQuest
	Harvesting    bool
	HarvestTimer  float32
	HarvestTarget [2]int
	HarvestPulse  float32
}

func NewGame() *Game {
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))

	station := buildStationMap()
	desert := buildDesertMap()
	canyon := buildGlassCanyonMap()
	ruins := buildCoreRuinsMap()

	player := Player{
		X:              6 * tileSize,
		Y:              9 * tileSize,
		W:              20,
		H:              20,
		FacingY:        1,
		Name:           "Commandant",
		Class:          "Ranger des Portails",
		Gold:           120,
		Fuel:           50,
		HP:             120,
		MaxHP:          120,
		Attack:         18,
		Defense:        8,
		Potions:        3,
		Cristaux:       0,
		Minerais:       0,
		WeaponLevel:    1,
		ArmorLevel:     1,
		ExtractorLevel: 1,
		World:          station.Name,
	}

	g := &Game{
		Mode: ModeMainMenu,
		Maps: map[string]*GameMap{
			station.Name: station,
			desert.Name:  desert,
			canyon.Name:  canyon,
			ruins.Name:   ruins,
		},
		CurrentMap:    station,
		Player:        player,
		QuestStage:    QuestMeetSol,
		Rng:           rng,
		BottomMessage: "Appuie sur Entrée pour commencer.",
		Camera: rl.Camera2D{
			Zoom: 2.0,
		},
	}
	g.centerCamera()
	return g
}

func (g *Game) resetRun() {
	station := g.Maps["Station Orbitale"]
	g.CurrentMap = station
	g.Player.X = 6 * tileSize
	g.Player.Y = 9 * tileSize
	g.Player.FacingX = 0
	g.Player.FacingY = 1
	g.Player.Gold = 120
	g.Player.Fuel = 50
	g.Player.HP = 120
	g.Player.MaxHP = 120
	g.Player.Attack = 18
	g.Player.Defense = 8
	g.Player.Potions = 3
	g.Player.Cristaux = 0
	g.Player.Minerais = 0
	g.Player.WeaponLevel = 1
	g.Player.ArmorLevel = 1
	g.Player.ExtractorLevel = 1
	g.Player.World = station.Name
	g.QuestStage = QuestMeetSol
	g.Mode = ModeWorld
	g.BottomMessage = "Nouvelle mission lancée. Va parler à Sol."
	g.CurrentShopID = ""
	g.CurrentVendor = ""
	g.Harvesting = false
	g.HarvestTimer = 0
	g.HarvestPulse = 0
	for _, gm := range g.Maps {
		for i := range gm.NPCs {
			gm.NPCs[i].Disabled = false
		}
		for _, node := range gm.CrystalNodes {
			node.Active = true
			node.Respawn = 0
		}
	}
	g.centerCamera()
}
