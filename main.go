package main

// Import des bibliothèques standard Go et de raylib-go pour le rendu 2D.
import (
	"fmt"
	"math"
	"math/rand"
	"sort"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Constantes globales du jeu.
const (
	screenWidth  = 1280
	screenHeight = 720

	tileSize     = 32
	playerSpeed  = 180.0
	interactDist = 42.0
)

// GameMode décrit l'écran ou le sous-système actif du jeu.
type GameMode int

// Liste des différents modes d'exécution du jeu.
const (
	ModeMainMenu GameMode = iota
	ModeWorld
	ModeInventory
	ModeShop
	ModeForge
	ModeBattle
	ModeWarpTravel
)

// TileType représente le type d'une case de la carte.
type TileType int

// Les différents matériaux / types de tuiles disponibles dans les cartes.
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

// GameModeQuest représente l'étape courante du scénario principal.
type GameModeQuest int

// Les grandes étapes de la progression narrative.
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

// Warp décrit un portail entre deux maps.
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

// NPC représente un personnage non joueur.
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

// Enemy contient les statistiques d'un ennemi de combat.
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

// CrystalNode représente un gisement récoltable sur la carte.
type CrystalNode struct {
	X       int
	Y       int
	Active  bool
	Respawn float32
}

// GameMap regroupe tout le contenu d'une zone jouable :
// tuiles, PNJ, portails, zones de danger et cristaux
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

// Player stocke l'état complet du héros : position, statistiques, etc...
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

// TravelSequence mémorise tous les paramètres d'une transition de portail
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

// Game est la structure centrale : elle contient l'état du jeu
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

// main initialise raylib, crée l'objet Game puis exécute la boucle principale
func main() {
	rl.InitWindow(screenWidth, screenHeight, "Tactifight - Les Sables Cosmiques")
	defer rl.CloseWindow()

	rl.SetTargetFPS(60)

	game := NewGame()
	for !rl.WindowShouldClose() {
		dt := rl.GetFrameTime()
		game.Update(dt)

		rl.BeginDrawing()
		rl.ClearBackground(rl.Black)
		game.Draw()
		rl.EndDrawing()
	}
}

// NewGame construit toutes les maps de départ, initialise le joueur
// et prépare l'état global du jeu avant le premier affichage.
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

// resetRun remet une partie à zéro : position, ressources, quête,
// boss réactivés et gisements de cristaux de nouveau disponibles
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

// Update est le point d'entrée logique appelé à chaque frame
// Il avance les timers globaux puis délègue la mise à jour au bon mode de jeu
func (g *Game) Update(dt float32) {
	g.Time += dt
	g.updateCrystalRespawns(dt)

	switch g.Mode {
	case ModeMainMenu:
		g.updateMainMenu()
	case ModeWorld:
		g.updateWorld(dt)
	case ModeInventory:
		g.updateInventory()
	case ModeShop:
		g.updateShop()
	case ModeForge:
		g.updateForge()
	case ModeBattle:
		g.updateBattle()
	case ModeWarpTravel:
		g.updateWarpTravel(dt)
	}
}

// Draw choisit quoi afficher selon le mode courant : monde, menu,
// overlays d'interface, combat ou voyage stellaire.
func (g *Game) Draw() {
	switch g.Mode {
	case ModeMainMenu:
		g.drawMainMenu()
	case ModeWorld:
		g.drawWorld()
	case ModeInventory:
		g.drawWorld()
		g.drawInventoryOverlay()
	case ModeShop:
		g.drawWorld()
		g.drawShopOverlay()
	case ModeForge:
		g.drawWorld()
		g.drawForgeOverlay()
	case ModeBattle:
		g.drawBattle()
	case ModeWarpTravel:
		g.drawWarpTravel()
	}
}

// updateMainMenu lit les entrées du menu principal
// Le joueur peut sélectionner Continuer, Nouvelle partie ou Quitter
func (g *Game) updateMainMenu() {
	if rl.IsKeyPressed(rl.KeyUp) {
		g.MenuIndex--
		if g.MenuIndex < 0 {
			g.MenuIndex = 2
		}
	}
	if rl.IsKeyPressed(rl.KeyDown) {
		g.MenuIndex++
		if g.MenuIndex > 2 {
			g.MenuIndex = 0
		}
	}
	if rl.IsKeyPressed(rl.KeyEnter) || rl.IsKeyPressed(rl.KeySpace) {
		switch g.MenuIndex {
		case 0:
			g.Mode = ModeWorld
			g.BottomMessage = "Mission en attente. Va parler à Sol."
		case 1:
			g.resetRun()
		case 2:
			rl.CloseWindow()
		}
	}
}

// drawMainMenu dessine le fond du menu, le titre et les options sélectionnables
func (g *Game) drawMainMenu() {
	rl.DrawRectangleGradientV(0, 0, screenWidth, screenHeight, rl.NewColor(8, 12, 24, 255), rl.NewColor(24, 16, 40, 255))
	for i := 0; i < 180; i++ {
		x := int32((i * 73) % screenWidth)
		y := int32((i * 41) % screenHeight)
		rl.DrawPixel(x, y, rl.NewColor(255, 255, 255, 160))
	}
	rl.DrawCircle(screenWidth-180, 120, 70, rl.NewColor(100, 180, 255, 40))
	rl.DrawCircle(160, 560, 120, rl.NewColor(120, 80, 255, 28))
	rl.DrawText("TACTIFIGHT", 390, 120, 74, rl.NewColor(226, 218, 94, 255))
	rl.DrawText("PORTAILS, CRISTAUX ET VOYAGE STELLAIRE", 250, 208, 28, rl.RayWhite)

	options := []string{"Continuer", "Nouvelle partie", "Quitter"}
	for i, label := range options {
		color := rl.LightGray
		prefix := "  "
		if i == g.MenuIndex {
			color = rl.NewColor(120, 210, 255, 255)
			prefix = "> "
		}
		rl.DrawText(prefix+label, 495, int32(330+i*68), 38, color)
	}
	rl.DrawText("Flèches : naviguer", 470, 595, 24, rl.Gray)
	rl.DrawText("Entrée : valider", 495, 625, 24, rl.Gray)
}

// updateWorld gère le coeur du gameplay d'exploration : déplacements,
// interaction au clavier, récolte, collisions, combats aléatoires et caméra
func (g *Game) updateWorld(dt float32) {
	g.Interaction = ""

	if g.Harvesting {
		g.HarvestTimer += dt
		g.HarvestPulse += dt * 8
		if g.HarvestTimer >= 0.95 {
			g.finishHarvest()
		}
		g.updateContextHint()
		g.centerCamera()
		return
	}

	if rl.IsKeyPressed(rl.KeyEscape) {
		g.Mode = ModeMainMenu
		g.BottomMessage = "Menu principal."
		return
	}
	if rl.IsKeyPressed(rl.KeyI) {
		g.Mode = ModeInventory
		return
	}

	moveX := float32(0)
	moveY := float32(0)
	if rl.IsKeyDown(rl.KeyLeft) || rl.IsKeyDown(rl.KeyA) {
		moveX -= 1
	}
	if rl.IsKeyDown(rl.KeyRight) || rl.IsKeyDown(rl.KeyD) {
		moveX += 1
	}
	if rl.IsKeyDown(rl.KeyUp) || rl.IsKeyDown(rl.KeyW) {
		moveY -= 1
	}
	if rl.IsKeyDown(rl.KeyDown) || rl.IsKeyDown(rl.KeyS) {
		moveY += 1
	}

	if moveX != 0 || moveY != 0 {
		if moveX != 0 && moveY != 0 {
			moveX *= 0.7071
			moveY *= 0.7071
		}
		g.Player.FacingX = moveX
		g.Player.FacingY = moveY
		oldTileX := int(g.Player.X) / tileSize
		oldTileY := int(g.Player.Y) / tileSize
		g.movePlayer(moveX*playerSpeed*dt, moveY*playerSpeed*dt)
		newTileX := int(g.Player.X) / tileSize
		newTileY := int(g.Player.Y) / tileSize
		if oldTileX != newTileX || oldTileY != newTileY {
			g.checkDangerTile(newTileX, newTileY)
		}
	}

	if rl.IsKeyPressed(rl.KeyE) {
		if g.tryInteractNPC() {
		} else if g.tryHarvestCrystal() {
		} else if g.tryWarp() {
		} else {
			g.BottomMessage = "Rien à faire ici."
		}
	}

	g.updateContextHint()
	g.centerCamera()
}

// updateCrystalRespawns fait revenir progressivement les gisements épuisés
func (g *Game) updateCrystalRespawns(dt float32) {
	for _, gm := range g.Maps {
		for _, node := range gm.CrystalNodes {
			if !node.Active && node.Respawn > 0 {
				node.Respawn -= dt
				if node.Respawn <= 0 {
					node.Active = true
					node.Respawn = 0
				}
			}
		}
	}
}

// updateInventory gère les raccourcis de l'inventaire : fermeture et usage de potion
func (g *Game) updateInventory() {
	if rl.IsKeyPressed(rl.KeyI) || rl.IsKeyPressed(rl.KeyQ) {
		g.Mode = ModeWorld
		return
	}
	if rl.IsKeyPressed(rl.KeyH) {
		if g.Player.Potions > 0 {
			g.Player.Potions--
			g.Player.HP += 40
			if g.Player.HP > g.Player.MaxHP {
				g.Player.HP = g.Player.MaxHP
			}
			g.BottomMessage = "Potion utilisée."
		} else {
			g.BottomMessage = "Aucune potion."
		}
	}
}

// updateShop applique les achats du marchand actuellement ouvert.
// Le contenu dépend du ShopID (ravitaillement ou cristaux)
func (g *Game) updateShop() {
	if rl.IsKeyPressed(rl.KeyQ) {
		g.Mode = ModeWorld
		g.BottomMessage = fmt.Sprintf("Tu quittes %s.", g.CurrentVendor)
		return
	}

	switch g.CurrentShopID {
	case "supply":
		if rl.IsKeyPressed(rl.KeyOne) {
			if g.Player.Gold >= 20 {
				g.Player.Gold -= 20
				g.Player.Potions++
				g.BottomMessage = "Potion achetée."
			} else {
				g.BottomMessage = "Pas assez d'or."
			}
		}
		if rl.IsKeyPressed(rl.KeyTwo) {
			if g.Player.Gold >= 15 {
				g.Player.Gold -= 15
				g.Player.Fuel += 20
				g.BottomMessage = "Cellule de carburant achetée."
			} else {
				g.BottomMessage = "Pas assez d'or."
			}
		}
		if rl.IsKeyPressed(rl.KeyThree) {
			if g.Player.Gold >= 45 {
				g.Player.Gold -= 45
				g.Player.MaxHP += 15
				g.Player.HP += 15
				g.BottomMessage = "Renfort médical installé."
			} else {
				g.BottomMessage = "Pas assez d'or."
			}
		}
	case "crystal":
		if rl.IsKeyPressed(rl.KeyOne) {
			if g.Player.Cristaux >= 2 {
				g.Player.Cristaux -= 2
				g.Player.Gold += 30
				g.BottomMessage = "Mira rachète 2 cristaux pour 30 or."
			} else {
				g.BottomMessage = "Il faut 2 cristaux."
			}
		}
		if rl.IsKeyPressed(rl.KeyTwo) {
			costGold := 35 + (g.Player.ExtractorLevel-1)*20
			costCrystals := 4 + (g.Player.ExtractorLevel-1)*2
			if g.Player.Gold >= costGold && g.Player.Cristaux >= costCrystals {
				g.Player.Gold -= costGold
				g.Player.Cristaux -= costCrystals
				g.Player.ExtractorLevel++
				g.BottomMessage = fmt.Sprintf("Extracteur amélioré niveau %d.", g.Player.ExtractorLevel)
			} else {
				g.BottomMessage = fmt.Sprintf("Il faut %d or et %d cristaux.", costGold, costCrystals)
			}
		}
		if rl.IsKeyPressed(rl.KeyThree) {
			if g.Player.Gold >= 25 {
				g.Player.Gold -= 25
				g.Player.Potions++
				g.Player.Fuel += 15
				g.BottomMessage = "Pack d'expédition acheté."
			} else {
				g.BottomMessage = "Pas assez d'or."
			}
		}
	}
}

// updateForge gère les améliorations d'arme, d'armure et les réparations
func (g *Game) updateForge() {
	if rl.IsKeyPressed(rl.KeyQ) {
		g.Mode = ModeWorld
		g.BottomMessage = "Tu quittes la forge."
		return
	}
	if rl.IsKeyPressed(rl.KeyOne) {
		if g.Player.Gold >= 35 && g.Player.Cristaux >= 2 {
			g.Player.Gold -= 35
			g.Player.Cristaux -= 2
			g.Player.WeaponLevel++
			g.Player.Attack += 4
			g.BottomMessage = "Arme améliorée."
		} else {
			g.BottomMessage = "Il faut 35 or et 2 cristaux."
		}
	}
	if rl.IsKeyPressed(rl.KeyTwo) {
		if g.Player.Gold >= 35 && g.Player.Minerais >= 2 {
			g.Player.Gold -= 35
			g.Player.Minerais -= 2
			g.Player.ArmorLevel++
			g.Player.Defense += 3
			g.BottomMessage = "Armure améliorée."
		} else {
			g.BottomMessage = "Il faut 35 or et 2 minerais."
		}
	}
	if rl.IsKeyPressed(rl.KeyThree) {
		if g.Player.Gold >= 20 {
			g.Player.Gold -= 20
			g.Player.HP = g.Player.MaxHP
			g.BottomMessage = "Réparation complète."
		} else {
			g.BottomMessage = "Pas assez d'or."
		}
	}
}

// updateBattle traite les entrées du combat tour par tour :
// attaquer, utiliser une potion ou tenter la fuite
func (g *Game) updateBattle() {
	if rl.IsKeyPressed(rl.KeyA) {
		damage := max(1, g.Player.Attack-g.Enemy.Defense/2+g.Rng.Intn(5)-1)
		g.Enemy.HP -= damage
		g.BottomMessage = fmt.Sprintf("Tu infliges %d dégâts.", damage)
		if g.Enemy.HP <= 0 {
			g.winBattle()
			return
		}
		g.enemyTurn()
		return
	}
	if rl.IsKeyPressed(rl.KeyH) {
		if g.Player.Potions > 0 {
			g.Player.Potions--
			g.Player.HP += 40
			if g.Player.HP > g.Player.MaxHP {
				g.Player.HP = g.Player.MaxHP
			}
			g.BottomMessage = "Potion consommée."
			g.enemyTurn()
		} else {
			g.BottomMessage = "Aucune potion."
		}
		return
	}
	if rl.IsKeyPressed(rl.KeyF) {
		if g.Enemy.BossID != "" {
			g.BottomMessage = "Impossible de fuir face à ce boss."
			g.enemyTurn()
			return
		}
		if g.Rng.Intn(100) < 55 {
			g.BottomMessage = "Fuite réussie."
			g.Mode = ModeWorld
		} else {
			g.BottomMessage = "Impossible de fuir."
			g.enemyTurn()
		}
	}
}

// enemyTurn applique la riposte de l'ennemi après l'action du joueur.
// En cas de défaite, le héros est renvoyé à la station
func (g *Game) enemyTurn() {
	damage := max(1, g.Enemy.Attack-g.Player.Defense/2+g.Rng.Intn(4)-1)
	g.Player.HP -= damage
	if g.Player.HP < 0 {
		g.Player.HP = 0
	}
	g.BottomMessage = fmt.Sprintf("%s te frappe pour %d dégâts.", g.Enemy.Name, damage)
	if g.Player.HP <= 0 {
		g.Player.HP = max(1, g.Player.MaxHP/2)
		g.CurrentMap = g.Maps["Station Orbitale"]
		g.Player.World = g.CurrentMap.Name
		g.Player.X = float32(12*tileSize + tileSize/2)
		g.Player.Y = float32(9*tileSize + tileSize/2)
		g.Mode = ModeWorld
		g.BottomMessage = "Défaite. Retour d'urgence à la station."
		g.centerCamera()
	}
}

// winBattle distribue les récompenses et débloque la suite du scénario
// si l'ennemi vaincu est un boss important
func (g *Game) winBattle() {
	g.Player.Gold += g.Enemy.Gold
	g.Player.Cristaux += g.Enemy.RewardCrystals
	g.Player.Minerais += g.Enemy.RewardMinerals
	g.BottomMessage = fmt.Sprintf("Victoire ! +%d or, +%d cristaux, +%d minerais.", g.Enemy.Gold, g.Enemy.RewardCrystals, g.Enemy.RewardMinerals)

	switch g.Enemy.BossID {
	case "alpha":
		g.disableBossNPC("alpha")
		if g.QuestStage < QuestEnterRuins {
			g.QuestStage = QuestEnterRuins
			g.BottomMessage = "Le Maraudeur Alpha tombe. Les Ruines du Noyau sont désormais accessibles."
		}
	case "guardian":
		g.disableBossNPC("guardian")
		if g.QuestStage < QuestReturnSol {
			g.QuestStage = QuestReturnSol
			g.BottomMessage = "Le Gardien du Noyau est détruit. Retourne voir Sol."
		}
	}

	g.Mode = ModeWorld
}

// disableBossNPC retire visuellement un boss de sa map après sa défaite
func (g *Game) disableBossNPC(id string) {
	for _, gm := range g.Maps {
		for i := range gm.NPCs {
			if gm.NPCs[i].BossID == id {
				gm.NPCs[i].Disabled = true
			}
		}
	}
}

// startRandomBattle sélectionne un ennemi adapté à la map courante,
// puis bascule le jeu en mode combat
func (g *Game) startRandomBattle() {
	switch g.CurrentMap.Name {
	case "Sables Cosmiques":
		templates := []Enemy{
			{Name: "Drone rogue", HP: 48, MaxHP: 48, Attack: 10, Defense: 4, Gold: 16, RewardCrystals: 1, RewardMinerals: 1},
			{Name: "Scorpion ionique", HP: 58, MaxHP: 58, Attack: 12, Defense: 5, Gold: 20, RewardCrystals: 1, RewardMinerals: 2},
			{Name: "Pillard des sables", HP: 66, MaxHP: 66, Attack: 13, Defense: 6, Gold: 24, RewardCrystals: 2, RewardMinerals: 1},
		}
		g.Enemy = templates[g.Rng.Intn(len(templates))]
	case "Canyon de Verre":
		templates := []Enemy{
			{Name: "Rôdeur prismatique", HP: 84, MaxHP: 84, Attack: 15, Defense: 8, Gold: 32, RewardCrystals: 2, RewardMinerals: 2},
			{Name: "Guêpe de silice", HP: 76, MaxHP: 76, Attack: 16, Defense: 7, Gold: 28, RewardCrystals: 3, RewardMinerals: 1},
		}
		g.Enemy = templates[g.Rng.Intn(len(templates))]
	case "Ruines du Noyau":
		templates := []Enemy{
			{Name: "Sentinelle fractale", HP: 110, MaxHP: 110, Attack: 18, Defense: 10, Gold: 40, RewardCrystals: 2, RewardMinerals: 3},
			{Name: "Spectre du noyau", HP: 120, MaxHP: 120, Attack: 19, Defense: 9, Gold: 44, RewardCrystals: 3, RewardMinerals: 2},
		}
		g.Enemy = templates[g.Rng.Intn(len(templates))]
	default:
		return
	}
	g.Mode = ModeBattle
	g.BottomMessage = fmt.Sprintf("Un %s surgit.", g.Enemy.Name)
}

// startBossBattle crée un boss précis à partir de son identifiant de scénario
func (g *Game) startBossBattle(id string) {
	switch id {
	case "alpha":
		g.Enemy = Enemy{Name: "Maraudeur Alpha", HP: 165, MaxHP: 165, Attack: 21, Defense: 11, Gold: 80, RewardCrystals: 4, RewardMinerals: 3, BossID: "alpha"}
	case "guardian":
		g.Enemy = Enemy{Name: "Gardien du Noyau", HP: 230, MaxHP: 230, Attack: 25, Defense: 14, Gold: 120, RewardCrystals: 6, RewardMinerals: 5, BossID: "guardian"}
	default:
		return
	}
	g.Mode = ModeBattle
	g.BottomMessage = fmt.Sprintf("%s engage le combat !", g.Enemy.Name)
}

// movePlayer tente d'abord le déplacement en X puis en Y
// Cette séparation rend la collision plus souple qu'un déplacement groupé
func (g *Game) movePlayer(dx, dy float32) {
	newX := g.Player.X + dx
	if !g.collides(newX, g.Player.Y) {
		g.Player.X = newX
	}
	newY := g.Player.Y + dy
	if !g.collides(g.Player.X, newY) {
		g.Player.Y = newY
	}
}

// collides teste les 4 coins de la hitbox du joueur pour savoir
// si une future position traverse une case bloquante
func (g *Game) collides(px, py float32) bool {
	halfW := g.Player.W / 2
	halfH := g.Player.H / 2
	points := [4]rl.Vector2{
		{X: px - halfW, Y: py - halfH},
		{X: px + halfW, Y: py - halfH},
		{X: px - halfW, Y: py + halfH},
		{X: px + halfW, Y: py + halfH},
	}
	for _, p := range points {
		tx := int(p.X) / tileSize
		ty := int(p.Y) / tileSize
		if g.isBlocked(tx, ty) {
			return true
		}
	}
	return false
}

// isBlocked indique si une case de tuile est traversable ou non
func (g *Game) isBlocked(tx, ty int) bool {
	if tx < 0 || ty < 0 || tx >= g.CurrentMap.Width || ty >= g.CurrentMap.Height {
		return true
	}
	tile := g.CurrentMap.Tiles[ty][tx]
	return tile == TileWall || tile == TileEnergy || tile == TileVoid
}

// checkDangerTile lance parfois un combat aléatoire quand le joueur
// entre dans une zone dangereuse de la map
func (g *Game) checkDangerTile(tx, ty int) {
	if g.CurrentMap.DangerZones[[2]int{tx, ty}] {
		chance := 18
		if g.CurrentMap.Name == "Ruines du Noyau" {
			chance = 24
		}
		if g.Rng.Intn(100) < chance {
			g.startRandomBattle()
		}
	}
}

// updateContextHint choisit le texte d'interaction à afficher dans le HUD,
// selon ce qui est le plus proche : PNJ, cristal ou portail
func (g *Game) updateContextHint() {
	playerTileX := int(g.Player.X) / tileSize
	playerTileY := int(g.Player.Y) / tileSize

	for _, npc := range g.CurrentMap.NPCs {
		if npc.Disabled {
			continue
		}
		if distance(g.Player.X, g.Player.Y, npc.X, npc.Y) <= interactDist {
			if npc.Role == "Boss" {
				g.Interaction = fmt.Sprintf("E - Défier %s", npc.Name)
			} else {
				g.Interaction = fmt.Sprintf("E - Parler à %s (%s)", npc.Name, npc.Role)
			}
			return
		}
	}

	for _, node := range g.CurrentMap.CrystalNodes {
		if !node.Active {
			continue
		}
		if abs(playerTileX-node.X) <= 1 && abs(playerTileY-node.Y) <= 1 {
			g.Interaction = fmt.Sprintf("E - Extraire le cristal (niv. %d)", g.Player.ExtractorLevel)
			return
		}
	}

	for _, warp := range g.CurrentMap.Warps {
		if abs(playerTileX-warp.X) <= 1 && abs(playerTileY-warp.Y) <= 1 {
			g.Interaction = fmt.Sprintf("E - %s", warp.Label)
			return
		}
	}
}

// tryInteractNPC cherche un PNJ à portée et déclenche l'action liée à son rôle.
// C'est ici qu'une grande partie du scénario avance
func (g *Game) tryInteractNPC() bool {
	for i := range g.CurrentMap.NPCs {
		npc := &g.CurrentMap.NPCs[i]
		if npc.Disabled {
			continue
		}
		if distance(g.Player.X, g.Player.Y, npc.X, npc.Y) > interactDist {
			continue
		}

		switch npc.Role {
		case "Marchand":
			g.CurrentShopID = npc.ShopID
			g.CurrentVendor = npc.Name
			g.Mode = ModeShop
			g.BottomMessage = fmt.Sprintf("%s ouvre ses réserves.", npc.Name)
		case "Cristallier":
			if g.QuestStage == QuestGatherCrystals && g.Player.Cristaux >= 5 {
				g.Player.Cristaux -= 5
				g.QuestStage = QuestUnlockCanyon
				g.BottomMessage = "Mira calibre le portail du Canyon. Le passage est ouvert."
			} else if g.QuestStage == QuestGatherCrystals {
				g.BottomMessage = fmt.Sprintf("Mira: rapporte-moi 5 cristaux. Tu en as %d.", g.Player.Cristaux)
			} else {
				g.CurrentShopID = npc.ShopID
				g.CurrentVendor = npc.Name
				g.Mode = ModeShop
				g.BottomMessage = fmt.Sprintf("%s affine ses offres cristallines.", npc.Name)
			}
		case "Forgeron":
			g.Mode = ModeForge
			g.BottomMessage = fmt.Sprintf("%s: 1 Arme, 2 Armure, 3 Réparer", npc.Name)
		case "Pilote":
			switch g.QuestStage {
			case QuestMeetSol:
				g.QuestStage = QuestGatherCrystals
				g.BottomMessage = "Sol: le réseau de portails s'écroule. Récupère 5 cristaux pour Mira."
			case QuestReturnSol:
				g.QuestStage = QuestCompleted
				g.Player.Gold += 150
				g.Player.MaxHP += 20
				g.Player.HP = g.Player.MaxHP
				g.BottomMessage = "Sol: mission accomplie. Récompense: 150 or et coque renforcée."
			case QuestCompleted:
				g.BottomMessage = "Sol: les routes stellaires te doivent une fière chandelle."
			default:
				g.BottomMessage = g.questReminderFromSol()
			}
		case "Guide":
			g.BottomMessage = npc.Dialogues[0]
		case "Éclaireur":
			g.BottomMessage = npc.Dialogues[0]
		case "Archiviste":
			g.BottomMessage = npc.Dialogues[0]
		case "Boss":
			if npc.BossID == "alpha" && g.QuestStage < QuestBeatAlpha {
				g.QuestStage = QuestBeatAlpha
			}
			if npc.BossID == "guardian" && g.QuestStage < QuestBeatCoreGuardian {
				g.QuestStage = QuestBeatCoreGuardian
			}
			g.startBossBattle(npc.BossID)
		default:
			if len(npc.Dialogues) > 0 {
				g.BottomMessage = npc.Dialogues[0]
			}
		}
		return true
	}
	return false
}

// questReminderFromSol retourne une phrase de rappel adaptée à l'étape actuelle
func (g *Game) questReminderFromSol() string {
	switch g.QuestStage {
	case QuestGatherCrystals:
		return "Sol: Mira a besoin de 5 cristaux pour réaligner le Canyon."
	case QuestUnlockCanyon:
		return "Sol: le portail du Canyon t'attend dans le désert."
	case QuestBeatAlpha:
		return "Sol: le Maraudeur Alpha verrouille l'accès aux ruines."
	case QuestEnterRuins:
		return "Sol: traverse les Ruines du Noyau et trouve le Gardien."
	case QuestBeatCoreGuardian:
		return "Sol: tiens bon, le Gardien est la dernière clé."
	default:
		return "Sol surveille les routes stellaires."
	}
}

// tryHarvestCrystal démarre l'animation de récolte si un gisement actif est proche
func (g *Game) tryHarvestCrystal() bool {
	playerTileX := int(g.Player.X) / tileSize
	playerTileY := int(g.Player.Y) / tileSize
	for _, node := range g.CurrentMap.CrystalNodes {
		if !node.Active {
			continue
		}
		if abs(playerTileX-node.X) <= 1 && abs(playerTileY-node.Y) <= 1 {
			g.Harvesting = true
			g.HarvestTimer = 0
			g.HarvestPulse = 0
			g.HarvestTarget = [2]int{node.X, node.Y}
			g.BottomMessage = "Extraction en cours..."
			return true
		}
	}
	return false
}

// finishHarvest termine l'extraction : il vide le gisement,
// donne les récompenses et programme le respawn
func (g *Game) finishHarvest() {
	node, ok := g.CurrentMap.CrystalNodes[g.HarvestTarget]
	if ok && node.Active {
		node.Active = false
		node.Respawn = 10 + float32(g.Rng.Intn(5))
		reward := 1
		if g.Player.ExtractorLevel >= 2 {
			reward += g.Rng.Intn(g.Player.ExtractorLevel)
		}
		g.Player.Cristaux += reward
		if g.Rng.Intn(100) < 30+g.Player.ExtractorLevel*10 {
			g.Player.Minerais++
			g.BottomMessage = fmt.Sprintf("Extraction réussie ! +%d cristaux, +1 minerai.", reward)
		} else {
			g.BottomMessage = fmt.Sprintf("Extraction réussie ! +%d cristaux.", reward)
		}
	}
	g.Harvesting = false
	g.HarvestTimer = 0
}

// tryWarp vérifie si le joueur se trouve près d'un portail
// Si le portail est débloqué, la cinématique de voyage est lancée
func (g *Game) tryWarp() bool {
	playerTileX := int(g.Player.X) / tileSize
	playerTileY := int(g.Player.Y) / tileSize
	for _, warp := range g.CurrentMap.Warps {
		if abs(playerTileX-warp.X) > 1 || abs(playerTileY-warp.Y) > 1 {
			continue
		}
		if !g.isWarpUnlocked(warp) {
			g.BottomMessage = warp.LockText
			return true
		}
		target, ok := g.Maps[warp.TargetMap]
		if !ok {
			g.BottomMessage = "Destination introuvable."
			return true
		}
		g.startWarpTravel(warp, target)
		return true
	}
	return false
}

// isWarpUnlocked compare l'étape de quête courante avec l'étape requise par le portail
func (g *Game) isWarpUnlocked(w Warp) bool {
	return g.QuestStage >= w.RequiredQuest
}

// centerCamera recale la caméra 2D sur la position du joueur
func (g *Game) centerCamera() {
	g.Camera.Target = rl.Vector2{X: g.Player.X, Y: g.Player.Y}
	g.Camera.Offset = rl.Vector2{X: screenWidth / 2, Y: screenHeight / 2}
}

// startWarpTravel prépare les données nécessaires à la transition spatiale :
// positions source/cible, étoiles et destination finale du joueur
func (g *Game) startWarpTravel(w Warp, target *GameMap) {
	stars := make([]rl.Vector2, 64)
	for i := range stars {
		stars[i] = rl.Vector2{X: float32(g.Rng.Intn(screenWidth + 320)), Y: float32(g.Rng.Intn(screenHeight))}
	}
	g.Travel = TravelSequence{
		SourceMap:     g.CurrentMap.Name,
		TargetMap:     target.Name,
		SourcePortalX: float32(w.X*tileSize + tileSize/2),
		SourcePortalY: float32(w.Y*tileSize + tileSize/2),
		TargetPortalX: float32(w.TargetX*tileSize + tileSize/2),
		TargetPortalY: float32(w.TargetY*tileSize + tileSize/2),
		TargetPlayerX: float32(w.TargetX*tileSize + tileSize/2),
		TargetPlayerY: float32(w.TargetY*tileSize + tileSize/2),
		Stars:         stars,
	}
	g.Mode = ModeWarpTravel
	g.BottomMessage = "Portail en cours d'initialisation..."
}

// updateWarpTravel fait avancer la cinématique phase par phase :
// zoom, noir, transit, noir, arrivée puis retour au monde
func (g *Game) updateWarpTravel(dt float32) {
	g.Travel.Timer += dt
	g.Travel.Total += dt
	switch g.Travel.Phase {
	case 0:
		if g.Travel.Timer >= 0.78 {
			g.Travel.Phase = 1
			g.Travel.Timer = 0
		}
	case 1:
		if g.Travel.Timer >= 0.22 {
			g.Travel.Phase = 2
			g.Travel.Timer = 0
		}
	case 2:
		for i := range g.Travel.Stars {
			speed := (180 + float32((i%7)*55)) * (0.75 + g.Travel.Timer*1.35)
			g.Travel.Stars[i].X -= speed * dt
			if g.Travel.Stars[i].X < -220 {
				g.Travel.Stars[i].X = screenWidth + float32(g.Rng.Intn(240))
				g.Travel.Stars[i].Y = float32(g.Rng.Intn(screenHeight))
			}
		}
		if g.Travel.Timer >= 1.85 {
			g.Travel.Phase = 3
			g.Travel.Timer = 0
		}
	case 3:
		if g.Travel.Timer >= 0.20 {
			target, ok := g.Maps[g.Travel.TargetMap]
			if ok {
				g.CurrentMap = target
				g.Player.World = target.Name
			}
			if g.Travel.TargetMap == "Canyon de Verre" && g.QuestStage == QuestUnlockCanyon {
				g.QuestStage = QuestBeatAlpha
			}
			if g.Travel.TargetMap == "Ruines du Noyau" && g.QuestStage == QuestEnterRuins {
				g.QuestStage = QuestBeatCoreGuardian
			}
			g.Player.X = g.Travel.TargetPlayerX
			g.Player.Y = g.Travel.TargetPlayerY
			g.Travel.Phase = 4
			g.Travel.Timer = 0
			g.centerCamera()
		}
	case 4:
		if g.Travel.Timer >= 0.95 {
			g.Mode = ModeWorld
			g.BottomMessage = fmt.Sprintf("Arrivée: %s", g.CurrentMap.Name)
			g.centerCamera()
		}
	}
}

// drawWorld dessine une frame complète du mode exploration :
// fond, tilemap, décors, cristaux, acteurs, effets puis HUD
func (g *Game) drawWorld() {
	g.drawMapBackdrop()
	g.drawFarDecorScreenSpace()

	rl.BeginMode2D(g.Camera)
	for y := 0; y < g.CurrentMap.Height; y++ {
		for x := 0; x < g.CurrentMap.Width; x++ {
			drawTile(x, y, g.CurrentMap.Tiles[y][x])
		}
	}
	g.drawWorldDecor()
	g.drawCrystalNodes()
	g.drawWarps()
	g.drawActors()
	if g.Harvesting {
		g.drawHarvestEffect()
	}
	rl.EndMode2D()

	g.drawHUD()
}

// drawMapBackdrop peint le ciel ou l'ambiance de base selon la map active
func (g *Game) drawMapBackdrop() {
	switch g.CurrentMap.Name {
	case "Station Orbitale":
		rl.DrawRectangleGradientV(0, 0, screenWidth, screenHeight, rl.NewColor(8, 12, 24, 255), rl.NewColor(18, 12, 28, 255))
		for i := 0; i < 90; i++ {
			x := int32((i*91 + 17) % screenWidth)
			y := int32((i*53 + 31) % screenHeight)
			rl.DrawPixel(x, y, rl.NewColor(255, 255, 255, 170))
		}
	case "Sables Cosmiques":
		rl.DrawRectangleGradientV(0, 0, screenWidth, screenHeight, rl.NewColor(28, 16, 10, 255), rl.NewColor(90, 60, 30, 255))
		rl.DrawCircle(screenWidth-180, 110, 84, rl.NewColor(255, 205, 110, 90))
	case "Canyon de Verre":
		rl.DrawRectangleGradientV(0, 0, screenWidth, screenHeight, rl.NewColor(20, 12, 34, 255), rl.NewColor(96, 60, 98, 255))
		rl.DrawCircle(170, 120, 70, rl.NewColor(160, 220, 255, 70))
	case "Ruines du Noyau":
		rl.DrawRectangleGradientV(0, 0, screenWidth, screenHeight, rl.NewColor(6, 18, 24, 255), rl.NewColor(14, 40, 50, 255))
		rl.DrawCircle(screenWidth/2, 100, 95, rl.NewColor(120, 255, 220, 35))
	}
}

// drawFarDecorScreenSpace ajoute des décors lointains non liés à la caméra
// pour donner plus de profondeur au paysage
func (g *Game) drawFarDecorScreenSpace() {
	switch g.CurrentMap.Name {
	case "Sables Cosmiques":
		rl.DrawTriangle(rl.Vector2{X: 40, Y: 510}, rl.Vector2{X: 320, Y: 310}, rl.Vector2{X: 600, Y: 510}, rl.NewColor(170, 130, 80, 110))
		rl.DrawTriangle(rl.Vector2{X: 460, Y: 520}, rl.Vector2{X: 760, Y: 290}, rl.Vector2{X: 1060, Y: 520}, rl.NewColor(150, 110, 65, 100))
	case "Canyon de Verre":
		rl.DrawTriangle(rl.Vector2{X: 70, Y: 560}, rl.Vector2{X: 260, Y: 240}, rl.Vector2{X: 450, Y: 560}, rl.NewColor(120, 70, 110, 120))
		rl.DrawTriangle(rl.Vector2{X: 760, Y: 560}, rl.Vector2{X: 980, Y: 220}, rl.Vector2{X: 1180, Y: 560}, rl.NewColor(155, 85, 130, 120))
	case "Ruines du Noyau":
		rl.DrawRectangle(100, 250, 160, 260, rl.NewColor(20, 55, 60, 70))
		rl.DrawRectangle(320, 210, 120, 300, rl.NewColor(20, 65, 70, 60))
		rl.DrawRectangle(930, 230, 180, 300, rl.NewColor(30, 80, 90, 70))
	}
}

// drawWorldDecor ajoute les éléments décoratifs posés dans l'espace du monde :
// plaques, rochers, piliers, spires et autres repères visuels
func (g *Game) drawWorldDecor() {
	switch g.CurrentMap.Name {
	case "Station Orbitale":
		drawLabelPlate(5*tileSize, 3*tileSize, "NOX")
		drawLabelPlate(10*tileSize, 3*tileSize, "FORGE")
		drawLabelPlate(15*tileSize, 3*tileSize, "SOL")
		drawLabelPlate(11*tileSize, 7*tileSize, "PORTAIL")
	case "Sables Cosmiques":
		drawLabelPlate(18*tileSize, 4*tileSize, "CANYON")
		drawLabelPlate(13*tileSize, 8*tileSize, "GISEMENTS")
		drawLabelPlate(7*tileSize, 10*tileSize, "DANGER")
		for _, p := range []rl.Vector2{{X: 9 * tileSize, Y: 4 * tileSize}, {X: 17 * tileSize, Y: 11 * tileSize}, {X: 20 * tileSize, Y: 6 * tileSize}} {
			drawRock(int32(p.X), int32(p.Y))
		}
	case "Canyon de Verre":
		drawLabelPlate(18*tileSize, 4*tileSize, "RUINES")
		drawLabelPlate(12*tileSize, 9*tileSize, "ALPHA")
		for _, p := range []rl.Vector2{{X: 6 * tileSize, Y: 3 * tileSize}, {X: 8 * tileSize, Y: 10 * tileSize}, {X: 17 * tileSize, Y: 12 * tileSize}} {
			drawCrystalSpire(int32(p.X), int32(p.Y), rl.NewColor(160, 220, 255, 160))
		}
	case "Ruines du Noyau":
		drawLabelPlate(12*tileSize, 7*tileSize, "NOYAU")
		for _, p := range []rl.Vector2{{X: 5 * tileSize, Y: 4 * tileSize}, {X: 7 * tileSize, Y: 11 * tileSize}, {X: 18 * tileSize, Y: 4 * tileSize}, {X: 19 * tileSize, Y: 12 * tileSize}} {
			drawPillar(int32(p.X), int32(p.Y))
		}
	}
}

// drawCrystalNodes dessine les gisements actifs avec pulsation et particules,
// ou un simple reste de minerai quand ils sont épuisés
func (g *Game) drawCrystalNodes() {
	for _, node := range g.CurrentMap.CrystalNodes {
		x := float32(node.X*tileSize + tileSize/2)
		y := float32(node.Y*tileSize + tileSize/2)
		if node.Active {
			pulse := float32(0.5 + 0.5*math.Sin(float64(g.Time*4+x*0.01)))
			rl.DrawCircleV(rl.Vector2{X: x, Y: y}, 16+4*pulse, rl.NewColor(90, 220, 255, alphaByte(36+24*pulse)))
			rl.DrawTriangle(rl.Vector2{X: x - 8, Y: y + 7}, rl.Vector2{X: x, Y: y - 14}, rl.Vector2{X: x + 8, Y: y + 7}, rl.NewColor(130, 255, 220, 255))
			rl.DrawTriangle(rl.Vector2{X: x - 5, Y: y + 4}, rl.Vector2{X: x, Y: y - 8}, rl.Vector2{X: x + 5, Y: y + 4}, rl.NewColor(220, 255, 255, 220))
			for i := 0; i < 3; i++ {
				a := float32(i)*2.1 + g.Time*1.6
				px := x + float32(math.Cos(float64(a)))*12
				py := y + float32(math.Sin(float64(a)))*10
				rl.DrawCircleV(rl.Vector2{X: px, Y: py}, 2, rl.NewColor(220, 255, 255, 180))
			}
		} else {
			rl.DrawCircleV(rl.Vector2{X: x, Y: y + 8}, 6, rl.NewColor(80, 70, 55, 180))
		}
	}
}

// drawWarps affiche chaque portail en version active ou verrouillée
func (g *Game) drawWarps() {
	for _, warp := range g.CurrentMap.Warps {
		x := float32(warp.X*tileSize + tileSize/2)
		y := float32(warp.Y*tileSize + tileSize/2)
		pulse := float32(0.75 + 0.25*math.Sin(float64(g.Time*4.0)))
		if !g.isWarpUnlocked(warp) {
			drawPortalLocked(x, y, pulse)
		} else {
			drawPortal(x, y, pulse)
		}
	}
}

// drawActors prépare la liste des personnages visibles, les trie par profondeur
// (ordre en Y) puis les dessine pour obtenir un bon recouvrement visuel
func (g *Game) drawActors() {
	type actor struct {
		name     string
		x        float32
		y        float32
		color    rl.Color
		isPlayer bool
	}
	actors := make([]actor, 0, len(g.CurrentMap.NPCs)+1)
	actors = append(actors, actor{name: g.Player.Name, x: g.Player.X, y: g.Player.Y, color: rl.NewColor(220, 70, 70, 255), isPlayer: true})
	for _, npc := range g.CurrentMap.NPCs {
		if npc.Disabled {
			continue
		}
		actors = append(actors, actor{name: npc.Name, x: npc.X, y: npc.Y, color: npc.Color})
	}
	sort.Slice(actors, func(i, j int) bool { return actors[i].y < actors[j].y })
	for _, a := range actors {
		moving := a.isPlayer && (rl.IsKeyDown(rl.KeyLeft) || rl.IsKeyDown(rl.KeyRight) || rl.IsKeyDown(rl.KeyUp) || rl.IsKeyDown(rl.KeyDown) || rl.IsKeyDown(rl.KeyA) || rl.IsKeyDown(rl.KeyD) || rl.IsKeyDown(rl.KeyW) || rl.IsKeyDown(rl.KeyS))
		facingX, facingY := float32(0), float32(1)
		if a.isPlayer {
			facingX = g.Player.FacingX
			facingY = g.Player.FacingY
		} else {
			facingY = 1
		}
		drawCharacter(a.x, a.y, a.color, facingX, facingY, moving, a.isPlayer)
		if !a.isPlayer {
			rl.DrawText(a.name, int32(a.x)-18, int32(a.y)-34, 8, rl.RayWhite)
		}
	}
}

// drawCharacter dessine un personnage amélioré avec plus de détails visuels
func drawCharacter(x, y float32, bodyColor rl.Color, facingX, facingY float32, moving bool, hero bool) {
	// Animation de marche plus réaliste
	time := rl.GetTime()
	walkCycle := float32(0)
	legLift := float32(0)
	armSwing := float32(0)
	bodyBob := float32(0)

	if moving {
		walkCycle = float32(math.Sin(float64(time * 8)))             // Cycle de marche
		legLift = float32(math.Abs(math.Sin(float64(time*8)))) * 1.5 // Jambes qui se lèvent
		armSwing = -walkCycle * 0.8                                  // Bras en opposition
		bodyBob = walkCycle * 0.3                                    // Corps qui bouge légèrement
	}

	shirt := bodyColor
	if hero {
		shirt = rl.NewColor(220, 70, 70, 255)
	}

	legOffset := float32(2)
	if facingY < 0 {
		legOffset = 1
	}

	// Appliquer le mouvement du corps
	y += bodyBob

	// Ombre améliorée
	shadowY := y + 6
	rl.DrawEllipse(int32(x), int32(shadowY), 6, 3, rl.NewColor(0, 0, 0, 60))

	// Jambes avec animation réaliste
	leftLegOffset := walkCycle * 1.5
	rightLegOffset := -walkCycle * 1.5
	leftLegLift := legLift * 0.5
	rightLegLift := -legLift * 0.5

	rl.DrawRectangleRounded(rl.Rectangle{X: x - 4 + leftLegOffset, Y: y + 7 - leftLegLift, Width: 6, Height: 12 + legOffset}, 0.3, 4, rl.NewColor(60, 60, 80, 255))
	rl.DrawRectangleRounded(rl.Rectangle{X: x + 2 + rightLegOffset, Y: y + 7 - rightLegLift, Width: 6, Height: 12 + legOffset}, 0.3, 4, rl.NewColor(60, 60, 80, 255))
	// Chaussures
	rl.DrawRectangleRounded(rl.Rectangle{X: x - 5 + leftLegOffset, Y: y + 18 + legOffset - leftLegLift, Width: 8, Height: 4}, 0.4, 4, rl.NewColor(40, 40, 50, 255))
	rl.DrawRectangleRounded(rl.Rectangle{X: x + 1 + rightLegOffset, Y: y + 18 + legOffset - rightLegLift, Width: 8, Height: 4}, 0.4, 4, rl.NewColor(40, 40, 50, 255))

	// Bras avec animation opposée aux jambes
	rl.DrawRectangleRounded(rl.Rectangle{X: x - 8 + armSwing, Y: y - 6, Width: 4, Height: 11}, 0.4, 3, rl.NewColor(215, 190, 170, 255))
	rl.DrawRectangleRounded(rl.Rectangle{X: x + 6 - armSwing, Y: y - 6, Width: 4, Height: 11}, 0.4, 3, rl.NewColor(215, 190, 170, 255))
	// Mains
	rl.DrawCircleV(rl.Vector2{X: x - 6 + armSwing, Y: y + 6}, 2, rl.NewColor(235, 220, 190, 255))
	rl.DrawCircleV(rl.Vector2{X: x + 8 - armSwing, Y: y + 6}, 2, rl.NewColor(235, 220, 190, 255))

	// Torse
	rl.DrawRectangleRounded(rl.Rectangle{X: x - 4, Y: y - 6, Width: 12, Height: 14}, 0.25, 6, shirt)

	// Tête plus détaillée avec bouche et cheveux, légèrement décalée à droite et plus haute, avec balancement
	headBob := walkCycle * 0.2
	rl.DrawCircleV(rl.Vector2{X: x + 1, Y: y - 10 + headBob}, 6, rl.NewColor(235, 220, 190, 255))

	// Yeux
	eyeOffset := float32(0)
	if facingX < -0.2 {
		eyeOffset = -1
	} else if facingX > 0.2 {
		eyeOffset = 1
	}
	rl.DrawCircleV(rl.Vector2{X: x - 1 + eyeOffset, Y: y - 12 + headBob}, 0.8, rl.Black)
	rl.DrawCircleV(rl.Vector2{X: x + 3 + eyeOffset, Y: y - 12 + headBob}, 0.8, rl.Black)

	// Bouche souriante
	rl.DrawLine(int32(x), int32(y-8+headBob), int32(x+2), int32(y-8+headBob), rl.NewColor(150, 90, 90, 255))

	// Cheveux simples
	rl.DrawTriangle(rl.Vector2{X: x - 5, Y: y - 14 + headBob}, rl.Vector2{X: x + 1, Y: y - 18 + headBob}, rl.Vector2{X: x + 7, Y: y - 14 + headBob}, rl.NewColor(80, 50, 30, 255))

	// Détails spécifiques au héros
	if hero {
		// Petite aura dorée
		rl.DrawCircleV(rl.Vector2{X: x, Y: y - 16}, 2, rl.NewColor(255, 230, 90, 150))
		// Cape miniature
		rl.DrawTriangle(rl.Vector2{X: x - 8, Y: y - 2}, rl.Vector2{X: x + 8, Y: y - 2}, rl.Vector2{X: x, Y: y + 4}, rl.NewColor(150, 50, 150, 100))
	}
}

// drawHarvestEffect rend l'effet de rayon et de particules pendant l'extraction d'un cristal
func (g *Game) drawHarvestEffect() {
	node, ok := g.CurrentMap.CrystalNodes[g.HarvestTarget]
	if !ok {
		return
	}
	px := float32(node.X*tileSize + tileSize/2)
	py := float32(node.Y*tileSize + tileSize/2)
	for i := 0; i < 5; i++ {
		a := g.HarvestPulse + float32(i)*1.25
		rx := px + float32(math.Cos(float64(a)))*12
		ry := py + float32(math.Sin(float64(a)))*12
		rl.DrawCircleV(rl.Vector2{X: rx, Y: ry}, 3, rl.NewColor(200, 255, 255, 180))
	}
	rl.DrawLine(int32(g.Player.X), int32(g.Player.Y-10), int32(px), int32(py), rl.NewColor(120, 230, 255, 220))
	rl.DrawCircleV(rl.Vector2{X: px, Y: py}, 22+4*float32(math.Sin(float64(g.HarvestPulse))), rl.NewColor(120, 230, 255, 40))
}

// drawHUD dessine la barre d'état, les ressources, le message courant
// et l'objectif principal du scénario
func (g *Game) drawHUD() {
	rl.DrawRectangle(0, 0, screenWidth, 76, rl.NewColor(8, 10, 18, 230))
	rl.DrawLine(0, 76, screenWidth, 76, rl.NewColor(214, 208, 0, 180))
	rl.DrawText(fmt.Sprintf("TACTIFIGHT | %s", g.CurrentMap.Name), 18, 12, 26, rl.NewColor(214, 208, 0, 255))
	rl.DrawText(fmt.Sprintf("PV %d/%d", g.Player.HP, g.Player.MaxHP), 18, 44, 18, rl.RayWhite)
	rl.DrawText(fmt.Sprintf("Or %d", g.Player.Gold), 150, 44, 18, rl.RayWhite)
	rl.DrawText(fmt.Sprintf("Fuel %d", g.Player.Fuel), 235, 44, 18, rl.RayWhite)
	rl.DrawText(fmt.Sprintf("Potions %d", g.Player.Potions), 335, 44, 18, rl.RayWhite)
	rl.DrawText(fmt.Sprintf("Cristaux %d", g.Player.Cristaux), 460, 44, 18, rl.RayWhite)
	rl.DrawText(fmt.Sprintf("Minerais %d", g.Player.Minerais), 610, 44, 18, rl.RayWhite)
	rl.DrawText(fmt.Sprintf("Extracteur %d", g.Player.ExtractorLevel), 780, 44, 18, rl.RayWhite)

	rl.DrawRectangle(0, screenHeight-100, screenWidth, 100, rl.NewColor(8, 10, 18, 235))
	rl.DrawLine(0, screenHeight-100, screenWidth, screenHeight-100, rl.NewColor(214, 208, 0, 180))
	if g.Interaction != "" {
		rl.DrawText(g.Interaction, 18, int32(screenHeight-88), 22, rl.NewColor(120, 200, 255, 255))
	}
	rl.DrawText("I - Inventaire | Echap - Menu", 830, int32(screenHeight-88), 20, rl.Gray)
	rl.DrawText(g.BottomMessage, 18, int32(screenHeight-54), 22, rl.RayWhite)
	rl.DrawText("OBJECTIF: "+g.objectiveText(), 18, int32(screenHeight-24), 18, rl.NewColor(226, 218, 94, 255))
}

// objectiveText convertit l'étape de quête courante en texte lisible pour le joueur
func (g *Game) objectiveText() string {
	switch g.QuestStage {
	case QuestMeetSol:
		return "Parler à Sol à la station"
	case QuestGatherCrystals:
		return fmt.Sprintf("Récolter 5 cristaux pour Mira (%d/5)", min(g.Player.Cristaux, 5))
	case QuestUnlockCanyon:
		return "Utiliser le portail du Canyon de Verre"
	case QuestBeatAlpha:
		return "Vaincre le Maraudeur Alpha dans le canyon"
	case QuestEnterRuins:
		return "Traverser vers les Ruines du Noyau"
	case QuestBeatCoreGuardian:
		return "Vaincre le Gardien du Noyau"
	case QuestReturnSol:
		return "Retourner voir Sol à la station"
	default:
		return "Mission accomplie"
	}
}

// drawInventoryOverlay affiche les statistiques et les ressources du joueur
func (g *Game) drawInventoryOverlay() {
	drawOverlayPanel("INVENTAIRE")
	rl.DrawText(fmt.Sprintf("Nom : %s", g.Player.Name), 330, 220, 28, rl.RayWhite)
	rl.DrawText(fmt.Sprintf("Classe : %s", g.Player.Class), 330, 260, 24, rl.LightGray)
	rl.DrawText(fmt.Sprintf("Attaque : %d", g.Player.Attack), 330, 300, 24, rl.LightGray)
	rl.DrawText(fmt.Sprintf("Défense : %d", g.Player.Defense), 330, 340, 24, rl.LightGray)
	rl.DrawText(fmt.Sprintf("Niveau arme : %d", g.Player.WeaponLevel), 330, 380, 24, rl.LightGray)
	rl.DrawText(fmt.Sprintf("Niveau armure : %d", g.Player.ArmorLevel), 330, 420, 24, rl.LightGray)
	rl.DrawText(fmt.Sprintf("Extracteur : %d", g.Player.ExtractorLevel), 330, 460, 24, rl.LightGray)

	rl.DrawText(fmt.Sprintf("Potions : %d", g.Player.Potions), 760, 220, 24, rl.RayWhite)
	rl.DrawText(fmt.Sprintf("Cristaux : %d", g.Player.Cristaux), 760, 260, 24, rl.RayWhite)
	rl.DrawText(fmt.Sprintf("Minerais : %d", g.Player.Minerais), 760, 300, 24, rl.RayWhite)
	rl.DrawText(fmt.Sprintf("Or : %d", g.Player.Gold), 760, 340, 24, rl.NewColor(214, 208, 0, 255))
	rl.DrawText("H - Utiliser une potion", 330, 520, 24, rl.NewColor(120, 200, 255, 255))
	rl.DrawText("Q ou I - Fermer", 330, 555, 24, rl.Gray)
}

// drawShopOverlay affiche l'interface d'achat correspondant au marchand actuel
func (g *Game) drawShopOverlay() {
	title := "MARCHAND"
	if g.CurrentShopID == "crystal" {
		title = "MIRA - LABO CRISTALLIN"
	}
	drawOverlayPanel(title)
	if g.CurrentShopID == "crystal" {
		costGold := 35 + (g.Player.ExtractorLevel-1)*20
		costCrystals := 4 + (g.Player.ExtractorLevel-1)*2
		rl.DrawText("1 - Revendre 2 cristaux .............. +30 or", 280, 235, 28, rl.RayWhite)
		rl.DrawText(fmt.Sprintf("2 - Upgrade extracteur ............ %d or + %d cristaux", costGold, costCrystals), 280, 295, 28, rl.RayWhite)
		rl.DrawText("3 - Pack d'expédition ............... 25 or", 280, 355, 28, rl.RayWhite)
		rl.DrawText("Mira améliore ton rendement de farm et rachète tes prises.", 280, 435, 22, rl.NewColor(120, 200, 255, 255))
	} else {
		rl.DrawText("1 - Potion (+1) ..................... 20 or", 300, 235, 28, rl.RayWhite)
		rl.DrawText("2 - Carburant (+20) ................. 15 or", 300, 295, 28, rl.RayWhite)
		rl.DrawText("3 - Renfort médical (+15 PV max) .... 45 or", 300, 355, 28, rl.RayWhite)
		rl.DrawText("Nox vend du ravitaillement pour l'exploration longue.", 300, 435, 22, rl.NewColor(120, 200, 255, 255))
	}
	rl.DrawText(fmt.Sprintf("Or actuel : %d", g.Player.Gold), 300, 495, 26, rl.NewColor(214, 208, 0, 255))
	rl.DrawText("Q - Quitter", 300, 535, 24, rl.Gray)
}

// drawForgeOverlay dessine l'interface de la forge et les coûts d'amélioration
func (g *Game) drawForgeOverlay() {
	drawOverlayPanel("FORGE")
	rl.DrawText("1 - Upgrade arme : 35 or + 2 cristaux", 300, 240, 28, rl.RayWhite)
	rl.DrawText("2 - Upgrade armure : 35 or + 2 minerais", 300, 300, 28, rl.RayWhite)
	rl.DrawText("3 - Réparation complète : 20 or", 300, 360, 28, rl.RayWhite)
	rl.DrawText(fmt.Sprintf("Cristaux : %d", g.Player.Cristaux), 300, 460, 24, rl.RayWhite)
	rl.DrawText(fmt.Sprintf("Minerais : %d", g.Player.Minerais), 520, 460, 24, rl.RayWhite)
	rl.DrawText(fmt.Sprintf("Or : %d", g.Player.Gold), 740, 460, 24, rl.NewColor(214, 208, 0, 255))
	rl.DrawText("Q - Quitter la forge", 300, 520, 24, rl.Gray)
}

// drawBattle affiche l'écran de combat, les portraits, les statistiques
// et les commandes disponibles pendant l'affrontement
func (g *Game) drawBattle() {
	rl.DrawRectangleGradientV(0, 0, screenWidth, screenHeight, rl.NewColor(18, 12, 18, 255), rl.NewColor(55, 30, 25, 255))
	rl.DrawText("TACTIFIGHT - COMBAT", 420, 48, 46, rl.NewColor(214, 208, 0, 255))

	// Panneaux des combattants - repositionnés pour un meilleur équilibre
	rl.DrawRectangleRounded(rl.Rectangle{X: 120, Y: 180, Width: 400, Height: 280}, 0.05, 8, rl.NewColor(15, 18, 30, 220))
	rl.DrawRectangleRounded(rl.Rectangle{X: 760, Y: 180, Width: 400, Height: 280}, 0.05, 8, rl.NewColor(15, 18, 30, 220))

	// Portraits repositionnés et plus grands
	drawBattlePortrait(320+100, 320, rl.NewColor(220, 70, 70, 255), true)
	drawBattlePortrait(960+100, 320, rl.NewColor(120, 150, 255, 255), false)

	// Statistiques du joueur - repositionnées
	rl.DrawText(g.Player.Name, 170, 220, 32, rl.RayWhite)
	rl.DrawText(fmt.Sprintf("PV : %d / %d", g.Player.HP, g.Player.MaxHP), 170, 270, 26, rl.LightGray)
	rl.DrawText(fmt.Sprintf("ATK : %d", g.Player.Attack), 170, 310, 24, rl.LightGray)
	rl.DrawText(fmt.Sprintf("DEF : %d", g.Player.Defense), 170, 340, 24, rl.LightGray)

	// Statistiques de l'ennemi - repositionnées
	enemyColor := rl.NewColor(255, 120, 120, 255)
	if g.Enemy.BossID != "" {
		enemyColor = rl.NewColor(255, 80, 140, 255)
	}
	rl.DrawText(g.Enemy.Name, 790, 220, 32, enemyColor)
	rl.DrawText(fmt.Sprintf("PV : %d / %d", g.Enemy.HP, g.Enemy.MaxHP), 790, 270, 26, rl.LightGray)
	rl.DrawText(fmt.Sprintf("ATK : %d", g.Enemy.Attack), 790, 310, 24, rl.LightGray)
	rl.DrawText(fmt.Sprintf("DEF : %d", g.Enemy.Defense), 790, 340, 24, rl.LightGray)

	// Barre de vie visuelle pour le joueur
	hpBarWidth := float32(200.0)
	hpRatio := float32(g.Player.HP) / float32(g.Player.MaxHP)
	rl.DrawRectangle(170, 250, int32(hpBarWidth), 12, rl.NewColor(100, 100, 100, 255))
	rl.DrawRectangle(170, 250, int32(hpBarWidth*hpRatio), 12, rl.NewColor(50, 200, 50, 255))

	// Barre de vie visuelle pour l'ennemi
	enemyHpRatio := float32(g.Enemy.HP) / float32(g.Enemy.MaxHP)
	rl.DrawRectangle(790, 250, int32(hpBarWidth), 12, rl.NewColor(100, 100, 100, 255))
	rl.DrawRectangle(790, 250, int32(hpBarWidth*enemyHpRatio), 12, rl.NewColor(200, 50, 50, 255))

	rl.DrawRectangleRounded(rl.Rectangle{X: 180, Y: 500, Width: 920, Height: 150}, 0.04, 8, rl.NewColor(8, 10, 18, 230))
	rl.DrawText("A - Attaquer", 240, 540, 28, rl.RayWhite)
	rl.DrawText("H - Potion", 470, 540, 28, rl.RayWhite)
	rl.DrawText("F - Fuir", 680, 540, 28, rl.RayWhite)
	rl.DrawText(fmt.Sprintf("Potions : %d", g.Player.Potions), 860, 540, 28, rl.NewColor(120, 200, 255, 255))
	rl.DrawText(g.BottomMessage, 200, 650, 24, rl.RayWhite)
}

// drawBattlePortrait dessine un portrait amélioré du combattant avec plus de détails
func drawBattlePortrait(x, y int32, color rl.Color, hero bool) {
	// Ombre plus réaliste
	rl.DrawEllipse(x, y+85, 45, 15, rl.NewColor(0, 0, 0, 80))

	// Corps principal plus détaillé
	bodyColor := color
	if hero {
		bodyColor = rl.NewColor(220, 70, 70, 255) // Rouge pour le héros
	} else {
		bodyColor = rl.NewColor(120, 150, 255, 255) // Bleu pour les ennemis
	}

	// Torse
	rl.DrawRectangleRounded(rl.Rectangle{X: float32(x - 35), Y: float32(y - 20), Width: 70, Height: 80}, 0.3, 8, bodyColor)

	// Bras
	rl.DrawRectangleRounded(rl.Rectangle{X: float32(x - 50), Y: float32(y - 10), Width: 15, Height: 45}, 0.4, 6, rl.NewColor(235, 220, 190, 255))
	rl.DrawRectangleRounded(rl.Rectangle{X: float32(x + 35), Y: float32(y - 10), Width: 15, Height: 45}, 0.4, 6, rl.NewColor(235, 220, 190, 255))

	// Jambes
	rl.DrawRectangleRounded(rl.Rectangle{X: float32(x - 20), Y: float32(y + 60), Width: 18, Height: 40}, 0.3, 6, rl.NewColor(60, 60, 80, 255))
	rl.DrawRectangleRounded(rl.Rectangle{X: float32(x + 2), Y: float32(y + 60), Width: 18, Height: 40}, 0.3, 6, rl.NewColor(60, 60, 80, 255))

	// Tête plus détaillée
	rl.DrawCircle(x, y-45, 28, rl.NewColor(235, 220, 190, 255))

	// Yeux
	eyeColor := rl.Black
	if hero {
		eyeColor = rl.NewColor(50, 100, 200, 255) // Yeux bleus pour le héros
	} else {
		eyeColor = rl.NewColor(150, 50, 50, 255) // Yeux rouges pour les ennemis
	}
	rl.DrawCircle(x-8, y-50, 4, eyeColor)
	rl.DrawCircle(x+8, y-50, 4, eyeColor)

	// Reflets dans les yeux
	rl.DrawCircle(x-7, y-52, 1, rl.White)
	rl.DrawCircle(x+9, y-52, 1, rl.White)

	// Bouche
	if hero {
		// Sourire pour le héros
		rl.DrawCircle(x, y-35, 3, rl.NewColor(200, 50, 50, 255))
		rl.DrawCircle(x-2, y-37, 1, rl.NewColor(235, 220, 190, 255))
		rl.DrawCircle(x+2, y-37, 1, rl.NewColor(235, 220, 190, 255))
	} else {
		// Expression neutre/menaçante pour les ennemis
		rl.DrawLine(x-6, y-35, x+6, y-35, rl.NewColor(150, 50, 50, 255))
	}

	// Détails spécifiques au héros
	if hero {
		// Aura dorée autour de la tête
		for i := 0; i < 8; i++ {
			angle := float64(i) * 45 * 3.14159 / 180
			starX := x + int32(math.Cos(angle)*35)
			starY := y - 45 + int32(math.Sin(angle)*35)
			rl.DrawCircle(starX, starY, 2, rl.NewColor(255, 230, 90, 200))
		}
		// Cape
		rl.DrawTriangle(rl.Vector2{X: float32(x - 40), Y: float32(y - 15)}, rl.Vector2{X: float32(x + 40), Y: float32(y - 15)}, rl.Vector2{X: float32(x), Y: float32(y + 30)}, rl.NewColor(150, 50, 150, 180))
	} else {
		// Cornes ou détails menaçants pour les ennemis
		rl.DrawTriangle(rl.Vector2{X: float32(x - 8), Y: float32(y - 70)}, rl.Vector2{X: float32(x - 4), Y: float32(y - 85)}, rl.Vector2{X: float32(x), Y: float32(y - 70)}, rl.NewColor(100, 20, 20, 255))
		rl.DrawTriangle(rl.Vector2{X: float32(x + 8), Y: float32(y - 70)}, rl.Vector2{X: float32(x + 4), Y: float32(y - 85)}, rl.Vector2{X: float32(x), Y: float32(y - 70)}, rl.NewColor(100, 20, 20, 255))
	}
}

// drawOverlayPanel est un utilitaire commun pour les panneaux d'overlay
// (inventaire, shop et forge)
func drawOverlayPanel(title string) {
	rl.DrawRectangle(0, 0, screenWidth, screenHeight, rl.NewColor(0, 0, 0, 120))
	rl.DrawRectangleRounded(rl.Rectangle{X: 220, Y: 140, Width: 840, Height: 460}, 0.04, 10, rl.NewColor(12, 15, 24, 240))
	rl.DrawRectangleRoundedLinesEx(rl.Rectangle{X: 220, Y: 140, Width: 840, Height: 460}, 0.04, 10, 2, rl.NewColor(214, 208, 0, 200))
	rl.DrawText(title, 450, 160, 34, rl.NewColor(214, 208, 0, 255))
}

// drawTile convertit un TileType en petit rendu visuel procédural case par case
func drawTile(tx, ty int, tile TileType) {
	x := int32(tx * tileSize)
	y := int32(ty * tileSize)
	switch tile {
	case TileSand:
		rl.DrawRectangle(x, y, tileSize, tileSize, rl.NewColor(188, 162, 92, 255))
		rl.DrawPixel(x+6, y+8, rl.NewColor(210, 190, 120, 255))
		rl.DrawPixel(x+18, y+20, rl.NewColor(140, 120, 60, 255))
	case TileMetal:
		rl.DrawRectangle(x, y, tileSize, tileSize, rl.NewColor(88, 96, 116, 255))
		rl.DrawLine(x, y+16, x+tileSize, y+16, rl.NewColor(120, 128, 150, 255))
		rl.DrawLine(x+16, y, x+16, y+tileSize, rl.NewColor(120, 128, 150, 255))
	case TileWall:
		rl.DrawRectangle(x, y, tileSize, tileSize, rl.NewColor(56, 42, 68, 255))
		rl.DrawRectangle(x+4, y+4, tileSize-8, tileSize-8, rl.NewColor(76, 58, 90, 255))
	case TileEnergy:
		rl.DrawRectangle(x, y, tileSize, tileSize, rl.NewColor(40, 120, 210, 255))
		rl.DrawCircle(x+8, y+10, 2, rl.NewColor(120, 220, 255, 200))
		rl.DrawCircle(x+24, y+20, 3, rl.NewColor(120, 220, 255, 180))
	case TileCrystal:
		rl.DrawRectangle(x, y, tileSize, tileSize, rl.NewColor(112, 88, 54, 255))
		rl.DrawCircle(x+16, y+22, 6, rl.NewColor(80, 66, 44, 255))
	case TileDanger:
		rl.DrawRectangle(x, y, tileSize, tileSize, rl.NewColor(154, 126, 62, 255))
		rl.DrawCircle(x+16, y+16, 5, rl.NewColor(220, 90, 90, 180))
	case TilePad:
		rl.DrawRectangle(x, y, tileSize, tileSize, rl.NewColor(70, 82, 100, 255))
		rl.DrawCircleLines(x+16, y+16, 8, rl.NewColor(100, 200, 255, 255))
		rl.DrawCircleLines(x+16, y+16, 12, rl.NewColor(100, 200, 255, 170))
	case TileRoad:
		rl.DrawRectangle(x, y, tileSize, tileSize, rl.NewColor(160, 142, 90, 255))
		rl.DrawLine(x, y+16, x+tileSize, y+16, rl.NewColor(190, 175, 120, 255))
	default:
		rl.DrawRectangle(x, y, tileSize, tileSize, rl.Black)
	}
}

// drawLabelPlate affiche une petite plaque de repère dans le décor
func drawLabelPlate(x, y int, label string) {
	rl.DrawRectangle(int32(x), int32(y), 52, 18, rl.NewColor(15, 18, 30, 210))
	rl.DrawRectangleLines(int32(x), int32(y), 52, 18, rl.NewColor(120, 200, 255, 255))
	rl.DrawText(label, int32(x+4), int32(y+5), 8, rl.RayWhite)
}

// drawPortal dessine un portail actif avec halo, anneaux et particules orbitantes
func drawPortal(x, y, pulse float32) {
	outer := float32(18 + pulse*5)
	inner := float32(10 + pulse*3)
	halo := float32(26 + pulse*8)
	rl.DrawCircleV(rl.Vector2{X: x, Y: y}, halo, rl.NewColor(60, 170, 255, 26))
	rl.DrawCircleLines(int32(x), int32(y), outer, rl.NewColor(130, 225, 255, 235))
	rl.DrawCircleLines(int32(x), int32(y), inner, rl.NewColor(200, 245, 255, 255))
	rl.DrawCircleV(rl.Vector2{X: x, Y: y}, inner-3, rl.NewColor(70, 120, 255, 150))
	for i := 0; i < 5; i++ {
		a := float32(i)*1.256 + pulse*2.7
		px := x + float32(math.Cos(float64(a)))*outer
		py := y + float32(math.Sin(float64(a)))*outer
		rl.DrawCircleV(rl.Vector2{X: px, Y: py}, 3, rl.NewColor(220, 245, 255, 220))
	}
}

// drawPortalLocked dessine une version plus rouge et fermée d'un portail indisponible
func drawPortalLocked(x, y, pulse float32) {
	outer := float32(18 + pulse*3)
	rl.DrawCircleLines(int32(x), int32(y), outer, rl.NewColor(180, 120, 120, 210))
	rl.DrawCircleLines(int32(x), int32(y), outer-6, rl.NewColor(255, 180, 180, 180))
	rl.DrawCircleV(rl.Vector2{X: x, Y: y}, outer-10, rl.NewColor(150, 30, 60, 90))
}

// drawRock dessine un petit rocher stylisé pour enrichir les maps désertiques
func drawRock(x, y int32) {
	rl.DrawCircle(x+12, y+18, 10, rl.NewColor(110, 95, 72, 255))
	rl.DrawCircle(x+22, y+20, 8, rl.NewColor(135, 116, 82, 255))
}

// drawCrystalSpire dessine une flèche / spire cristalline dans le décor
func drawCrystalSpire(x, y int32, color rl.Color) {
	rl.DrawTriangle(rl.Vector2{X: float32(x + 10), Y: float32(y + 26)}, rl.Vector2{X: float32(x + 18), Y: float32(y)}, rl.Vector2{X: float32(x + 28), Y: float32(y + 26)}, color)
}

// drawPillar dessine un pilier simple utilisé dans les ruines
func drawPillar(x, y int32) {
	rl.DrawRectangle(x+8, y, 16, 30, rl.NewColor(70, 100, 110, 255))
	rl.DrawRectangle(x+4, y+24, 24, 8, rl.NewColor(100, 150, 160, 255))
}

// drawWarpTravel choisit le rendu visuel de chaque phase de voyage inter-maps
func (g *Game) drawWarpTravel() {
	switch g.Travel.Phase {
	case 0:
		t := clampf(g.Travel.Timer/0.78, 0, 1)
		zoom := float32(2.0 + easeOutCubic(t)*3.1)
		g.drawWarpZoomScene(g.Travel.SourceMap, g.Travel.SourcePortalX, g.Travel.SourcePortalY, zoom, t, false)
		glow := alphaByte(120 + 100*t)
		rl.DrawRectangleGradientV(0, 0, screenWidth, screenHeight, rl.NewColor(10, 16, 34, 0), rl.NewColor(6, 8, 18, glow))
		rl.DrawText("Synchronisation du saut", 430, 64, 34, rl.NewColor(220, 240, 255, 235))
	case 1:
		t := clampf(g.Travel.Timer/0.22, 0, 1)
		alphaWhite := alphaByte(255 * (1 - t))
		alphaBlack := alphaByte(255 * t)
		rl.DrawRectangle(0, 0, screenWidth, screenHeight, rl.NewColor(210, 245, 255, alphaWhite))
		rl.DrawRectangle(0, 0, screenWidth, screenHeight, rl.NewColor(0, 0, 0, alphaBlack))
	case 2:
		g.drawStylishStellarTransit()
	case 3:
		t := clampf(g.Travel.Timer/0.20, 0, 1)
		rl.DrawRectangle(0, 0, screenWidth, screenHeight, rl.NewColor(0, 0, 0, alphaByte(220+35*t)))
		rl.DrawCircle(screenWidth/2, screenHeight/2, 30+t*120, rl.NewColor(90, 160, 255, alphaByte(30*(1-t))))
	case 4:
		t := clampf(g.Travel.Timer/0.95, 0, 1)
		zoom := float32(4.9 - easeOutCubic(t)*2.9)
		g.drawWarpZoomScene(g.Travel.TargetMap, g.Travel.TargetPortalX, g.Travel.TargetPortalY, zoom, t, true)
		bloom := alphaByte(170 * (1 - t))
		rl.DrawRectangle(0, 0, screenWidth, screenHeight, rl.NewColor(120, 200, 255, bloom/6))
		rl.DrawCircle(screenWidth/2, screenHeight/2, 220*(1-t)+20, rl.NewColor(120, 200, 255, bloom/4))
	}
}

// drawWarpZoomScene reconstruit temporairement une scène centrée sur un portail
// pour les phases de zoom avant/après le transit
func (g *Game) drawWarpZoomScene(mapName string, portalX, portalY, zoom, t float32, arrival bool) {
	gm, ok := g.Maps[mapName]
	if !ok {
		return
	}
	g.drawMapBackdropByName(mapName)
	cam := rl.Camera2D{
		Target: rl.Vector2{X: portalX, Y: portalY},
		Offset: rl.Vector2{X: screenWidth / 2, Y: screenHeight / 2},
		Zoom:   zoom,
	}
	rl.BeginMode2D(cam)
	for y := 0; y < gm.Height; y++ {
		for x := 0; x < gm.Width; x++ {
			drawTile(x, y, gm.Tiles[y][x])
		}
	}
	for _, node := range gm.CrystalNodes {
		if node.Active {
			cx := float32(node.X*tileSize + tileSize/2)
			cy := float32(node.Y*tileSize + tileSize/2)
			rl.DrawTriangle(rl.Vector2{X: cx - 8, Y: cy + 7}, rl.Vector2{X: cx, Y: cy - 14}, rl.Vector2{X: cx + 8, Y: cy + 7}, rl.NewColor(130, 255, 220, 255))
		}
	}
	for _, warp := range gm.Warps {
		wx := float32(warp.X*tileSize + tileSize/2)
		wy := float32(warp.Y*tileSize + tileSize/2)
		drawPortal(wx, wy, 1.0+0.35*float32(math.Sin(float64(g.Time*7+t*9))))
	}
	for _, npc := range gm.NPCs {
		if npc.Disabled {
			continue
		}
		drawCharacter(npc.X, npc.Y, npc.Color, 0, 1, false, false)
	}
	if arrival {
		materialize := 1 - float32(math.Abs(float64(t*2-1)))
		px := g.Travel.TargetPlayerX
		py := g.Travel.TargetPlayerY
		rl.DrawCircleV(rl.Vector2{X: px, Y: py - 8}, 16+8*materialize, rl.NewColor(120, 220, 255, alphaByte(45+70*materialize)))
		drawCharacter(px, py, rl.NewColor(220, 70, 70, alphaByte(120+120*t)), g.Player.FacingX, g.Player.FacingY, false, true)
	} else {
		pull := easeInOutSine(t)
		px := g.Player.X + (portalX-g.Player.X)*pull
		py := g.Player.Y + (portalY-g.Player.Y)*pull
		drawCharacter(px, py, rl.NewColor(220, 70, 70, 255), g.Player.FacingX, g.Player.FacingY, false, true)
	}
	rl.EndMode2D()
}

// drawMapBackdropByName est la variante stateless du fond de map,
// utilisée pendant les cinématiques où la map active n'est pas encore changée
func (g *Game) drawMapBackdropByName(name string) {
	switch name {
	case "Station Orbitale":
		rl.DrawRectangleGradientV(0, 0, screenWidth, screenHeight, rl.NewColor(8, 12, 24, 255), rl.NewColor(18, 12, 28, 255))
	case "Sables Cosmiques":
		rl.DrawRectangleGradientV(0, 0, screenWidth, screenHeight, rl.NewColor(28, 16, 10, 255), rl.NewColor(90, 60, 30, 255))
	case "Canyon de Verre":
		rl.DrawRectangleGradientV(0, 0, screenWidth, screenHeight, rl.NewColor(20, 12, 34, 255), rl.NewColor(96, 60, 98, 255))
	case "Ruines du Noyau":
		rl.DrawRectangleGradientV(0, 0, screenWidth, screenHeight, rl.NewColor(6, 18, 24, 255), rl.NewColor(14, 40, 50, 255))
	}
}

// drawStylishStellarTransit dessine le tunnel de voyage : nébuleuses,
// anneaux, étoiles en traînée, vaisseau et texte d'ambiance
func (g *Game) drawStylishStellarTransit() {
	t := clampf(g.Travel.Timer/1.85, 0, 1)
	rl.DrawRectangleGradientV(0, 0, screenWidth, screenHeight, rl.NewColor(2, 4, 18, 255), rl.NewColor(18, 4, 34, 255))
	nebulaPulse := float32(0.5 + 0.5*math.Sin(float64(g.Travel.Total*1.8)))
	rl.DrawCircle(screenWidth/2+180, screenHeight/2-80, 210, rl.NewColor(90, 40, 170, alphaByte(20+25*nebulaPulse)))
	rl.DrawCircle(screenWidth/2-220, screenHeight/2+40, 180, rl.NewColor(30, 110, 220, alphaByte(18+24*(1-nebulaPulse))))
	rl.DrawCircle(screenWidth/2, screenHeight/2, 100+140*t, rl.NewColor(120, 210, 255, alphaByte(18+24*t)))
	for i, s := range g.Travel.Stars {
		depth := float32((i%6)+1) / 6
		streak := float32(18 + 150*t*depth*depth)
		h := float32(1 + depth*2.4)
		colA := alphaByte(150 + depth*90)
		rl.DrawRectangle(int32(s.X-streak), int32(s.Y-h/2), int32(streak), int32(h), rl.NewColor(150, 210, 255, colA))
		rl.DrawCircle(int32(s.X), int32(s.Y), 1+depth, rl.NewColor(240, 250, 255, 230))
	}
	for i := 0; i < 6; i++ {
		phase := float32(i)/6 + t*1.35
		radius := float32(60 + 520*float32(math.Mod(float64(phase), 1.0)))
		alpha := uint8(110 - i*14)
		rl.DrawCircleLines(screenWidth/2, screenHeight/2, radius, rl.NewColor(130, 220, 255, alpha))
	}
	vignette := alphaByte(120 + 80*t)
	rl.DrawRectangle(0, 0, screenWidth, 70, rl.NewColor(0, 0, 0, vignette))
	rl.DrawRectangle(0, screenHeight-70, screenWidth, 70, rl.NewColor(0, 0, 0, vignette))
	shipX := float32(250 + easeInOutSine(t)*420)
	shipY := float32(screenHeight/2) + float32(math.Sin(float64(g.Travel.Total*8)))*8
	drawTravelShipStylish(shipX, shipY, t)
	rl.DrawText("TRANSIT STELLAIRE", 420, 82, 38, rl.NewColor(226, 240, 255, 240))
	rl.DrawText("Canal hyperluminique stabilisé", 385, 124, 22, rl.NewColor(150, 210, 255, 220))
}

// drawTravelShipStylish dessine le petit vaisseau de la cinématique de transit
func drawTravelShipStylish(x, y, t float32) {
	tilt := float32(math.Sin(float64(t*9))) * 3
	core := rl.NewColor(168, 188, 230, 255)
	shadow := rl.NewColor(90, 110, 160, 255)
	rl.DrawTriangle(rl.Vector2{X: x - 42, Y: y + tilt}, rl.Vector2{X: x + 16, Y: y - 12 + tilt}, rl.Vector2{X: x + 48, Y: y + tilt}, core)
	rl.DrawTriangle(rl.Vector2{X: x - 42, Y: y + tilt}, rl.Vector2{X: x + 48, Y: y + tilt}, rl.Vector2{X: x + 14, Y: y + 14 + tilt}, shadow)
	rl.DrawTriangle(rl.Vector2{X: x - 18, Y: y + tilt}, rl.Vector2{X: x - 54, Y: y - 18 + tilt}, rl.Vector2{X: x - 52, Y: y + 18 + tilt}, rl.NewColor(255, 160, 96, 220))
	rl.DrawTriangle(rl.Vector2{X: x - 2, Y: y + 2 + tilt}, rl.Vector2{X: x + 18, Y: y - 4 + tilt}, rl.Vector2{X: x + 10, Y: y + 9 + tilt}, rl.NewColor(120, 230, 255, 255))
	for i := 0; i < 7; i++ {
		trail := float32(i) * 18
		size := float32(12 - i)
		if size < 2 {
			size = 2
		}
		alpha := uint8(160 - i*20)
		rl.DrawCircleV(rl.Vector2{X: x - 52 - trail, Y: y + tilt}, size, rl.NewColor(100, 210, 255, alpha))
		rl.DrawCircleV(rl.Vector2{X: x - 52 - trail*1.15, Y: y + tilt}, size*0.5, rl.NewColor(255, 180, 110, alpha))
	}
}

// clampf borne une valeur flottante dans un intervalle donné
func clampf(v, minV, maxV float32) float32 {
	if v < minV {
		return minV
	}
	if v > maxV {
		return maxV
	}
	return v
}

// alphaByte convertit un float en valeur alpha valide entre 0 et 255
func alphaByte(v float32) uint8 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return uint8(v)
}

// easeOutCubic fournit une interpolation douce qui ralentit vers la fin
func easeOutCubic(t float32) float32 {
	u := 1 - t
	return 1 - u*u*u
}

// easeInOutSine fournit une interpolation sinusoïdale douce au départ et à l'arrivée
func easeInOutSine(t float32) float32 {
	return float32(-(math.Cos(float64(math.Pi*t)) - 1) / 2)
}

// buildStationMap construit la station, qui sert de hub principal au joueur
func buildStationMap() *GameMap {
	raw := []string{
		"WWWWWWWWWWWWWWWWWWWWWWWW",
		"WMMMMMMMMMMMMMMMMMMMMMMW",
		"WMMMMMMMMMMMMMMMMMMMMMMW",
		"WMMMWMMMWMMMMWMMMWMMMMMW",
		"WMMMWMMMWMMMMWMMMWMMMMMW",
		"WMMMMMMMMRRRRMMMMMMMMMMW",
		"WMMMMMMMMRRRRMMMMMMMMMMW",
		"WMMMMMMMMRRRRMMMMMMMMMMW",
		"WMMMMMPPPPRRRRMMMMPPPPMW",
		"WMMMMMPPPPRRRRMMMMPPPPMW",
		"WMMMMMMMMRRRRMMMMMMMMMMW",
		"WMMMMMMMMRRRRMMMMMMMMMMW",
		"WMMMMMMMMRRRRMMMMMMMMMMW",
		"WMMMMMMMMMMMMMMMMMMMMMMW",
		"WMMMMMMMMMMMMMMMMMMMMMMW",
		"WWWWWWWWWWWWWWWWWWWWWWWW",
	}
	return &GameMap{
		Name:         "Station Orbitale",
		Width:        len(raw[0]),
		Height:       len(raw),
		Tiles:        parseTiles(raw),
		DangerZones:  map[[2]int]bool{},
		CrystalNodes: map[[2]int]*CrystalNode{},
		Warps: []Warp{
			{X: 11, Y: 8, TargetMap: "Sables Cosmiques", TargetX: 2, TargetY: 7, Label: "Prendre le portail du désert", RequiredQuest: QuestMeetSol},
		},
		NPCs: []NPC{
			{Name: "Nox", Role: "Marchand", ShopID: "supply", X: float32(5*tileSize + 16), Y: float32(5*tileSize + 16), Color: rl.NewColor(255, 170, 60, 255), Dialogues: []string{"Besoin de provisions ?"}},
			{Name: "Vera", Role: "Forgeron", X: float32(10*tileSize + 16), Y: float32(5*tileSize + 16), Color: rl.NewColor(170, 120, 255, 255), Dialogues: []string{"La forge est prête."}},
			{Name: "Sol", Role: "Pilote", X: float32(15*tileSize + 16), Y: float32(5*tileSize + 16), Color: rl.NewColor(80, 200, 255, 255), Dialogues: []string{"Hangar opérationnel."}},
			{Name: "Kael", Role: "Guide", X: float32(8*tileSize + 16), Y: float32(11*tileSize + 16), Color: rl.NewColor(100, 240, 140, 255), Dialogues: []string{"Le désert cache des gisements, mais aussi des prédateurs."}},
		},
		Message: "Hub principal.",
	}
}

// buildDesertMap construit les Sables Cosmiques, première grande zone d'exploration
func buildDesertMap() *GameMap {
	raw := []string{
		"WWWWWWWWWWWWWWWWWWWWWWWW",
		"WSSSSSSSSSSSSSSSSSSSSSSW",
		"WSSSCCCCSSSSSSSSSSSSSSSW",
		"WSSSCCCCSSSSSSSSSCCCSSSW",
		"WSSSSSSSSSSSEEEESCCCSSSW",
		"WSSSSSSSRRRREEEESSSSSSSW",
		"WSSSSSSSRRRRSSSSSSSSSSSW",
		"WPSSSSSSRRRRSSSSDDDDDSSW",
		"WSSSSSSSSSSSSSSSDDDDDSSW",
		"WSSSSSSSSSSSCCSSDDDDDSSW",
		"WSSSSSSDDDDSSCCSSSSSSSSW",
		"WSSSSSSDDDDSSSSSSSSSSSSW",
		"WSSSSSSSSSSSSSSSSSSSSSSW",
		"WSSSSSSSSSSSSSSSSSSSSPSW",
		"WSSSSSSSSSSSSSSSSSSSSSSW",
		"WWWWWWWWWWWWWWWWWWWWWWWW",
	}
	dangerZones, crystalNodes := scanSpecialNodes(raw)
	return &GameMap{
		Name:         "Sables Cosmiques",
		Width:        len(raw[0]),
		Height:       len(raw),
		Tiles:        parseTiles(raw),
		DangerZones:  dangerZones,
		CrystalNodes: crystalNodes,
		Warps: []Warp{
			{X: 1, Y: 7, TargetMap: "Station Orbitale", TargetX: 11, TargetY: 8, Label: "Retour station", RequiredQuest: QuestMeetSol},
			{X: 22, Y: 13, TargetMap: "Canyon de Verre", TargetX: 2, TargetY: 8, Label: "Ouvrir le portail du Canyon", RequiredQuest: QuestUnlockCanyon, LockText: "Le portail du Canyon est encore instable. Mira doit le calibrer."},
		},
		NPCs: []NPC{
			{Name: "Rho", Role: "Éclaireur", X: float32(6*tileSize + 16), Y: float32(6*tileSize + 16), Color: rl.NewColor(240, 240, 120, 255), Dialogues: []string{"Les drones patrouillent dans les zones rouges."}},
			{Name: "Mira", Role: "Cristallier", ShopID: "crystal", X: float32(14*tileSize + 16), Y: float32(9*tileSize + 16), Color: rl.NewColor(255, 120, 180, 255), Dialogues: []string{"Les cristaux ne servent à rien s'ils ne sont pas raffinés."}},
		},
		Message: "Désert spatial.",
	}
}

// buildGlassCanyonMap construit le Canyon de Verre, zone intermédiaire avec boss Alpha
func buildGlassCanyonMap() *GameMap {
	raw := []string{
		"WWWWWWWWWWWWWWWWWWWWWWWW",
		"WSSSSSSSSSSSSSSSSSSSSSSW",
		"WSSSCCCCSSSSSSSSSSSSSSSW",
		"WSSSSSSSSSSRRRRSSSSSSSSW",
		"WSSSDDDDSSSRRRRSSSDDDDSW",
		"WSSSDDDDSSSRRRRSSSDDDDSW",
		"WSSSSSSSSSSRRRRSSSSSSSSW",
		"WSSSCCCCSSSSSSSSSSSSSSSW",
		"WPSSSSSSSSSSSSSSSSSSSSPW",
		"WSSSSSSSSSSSRRRRSSSSSSSW",
		"WSSSDDDDSSSSRRRRSSDDDDSW",
		"WSSSDDDDSSSSRRRRSSDDDDSW",
		"WSSSSSSSSSSSSSSSSSSSSSSW",
		"WSSSSSSSSSSSCCCCSSSSSSSW",
		"WSSSSSSSSSSSSSSSSSSSSSSW",
		"WWWWWWWWWWWWWWWWWWWWWWWW",
	}
	dangerZones, crystalNodes := scanSpecialNodes(raw)
	return &GameMap{
		Name:         "Canyon de Verre",
		Width:        len(raw[0]),
		Height:       len(raw),
		Tiles:        parseTiles(raw),
		DangerZones:  dangerZones,
		CrystalNodes: crystalNodes,
		Warps: []Warp{
			{X: 1, Y: 8, TargetMap: "Sables Cosmiques", TargetX: 22, TargetY: 13, Label: "Retour désert", RequiredQuest: QuestMeetSol},
			{X: 22, Y: 8, TargetMap: "Ruines du Noyau", TargetX: 2, TargetY: 8, Label: "Traverser vers les Ruines du Noyau", RequiredQuest: QuestEnterRuins, LockText: "Les Ruines du Noyau restent scellées tant que l'Alpha règne."},
		},
		NPCs: []NPC{
			{Name: "Archiviste Nyx", Role: "Archiviste", X: float32(7*tileSize + 16), Y: float32(3*tileSize + 16), Color: rl.NewColor(180, 220, 255, 255), Dialogues: []string{"Le Maraudeur Alpha capte l'énergie du canyon. Brise son emprise."}},
			{Name: "Maraudeur Alpha", Role: "Boss", BossID: "alpha", X: float32(13*tileSize + 16), Y: float32(9*tileSize + 16), Color: rl.NewColor(255, 80, 120, 255), Dialogues: []string{"Tu n'iras pas plus loin."}},
		},
		Message: "Falaises prismatiques.",
	}
}

// buildCoreRuinsMap construit la dernière zone du scénario : les Ruines du Noyau
func buildCoreRuinsMap() *GameMap {
	raw := []string{
		"WWWWWWWWWWWWWWWWWWWWWWWW",
		"WMMMMMMMMMMMMMMMMMMMMMMW",
		"WMMSSSSSSSSSSSSSSSSSSMMW",
		"WMMSSCCCCSSSSSSSSCCCCMMW",
		"WMMSSDDDDSSRRRRSSDDDDMMW",
		"WMMSSDDDDSSRRRRSSDDDDMMW",
		"WMMSSSSSSSSRRRRSSSSSSMMW",
		"WMMSSSSSSSSRRRRSSSSSSMMW",
		"WPMRRRRRRRRRPPPRRRRRRMPW",
		"WMMSSSSSSSSRRRRSSSSSSMMW",
		"WMMSSSSSSSSRRRRSSSSSSMMW",
		"WMMSSDDDDSSRRRRSSDDDDMMW",
		"WMMSSDDDDSSRRRRSSDDDDMMW",
		"WMMSSCCCCSSSSSSSSCCCCMMW",
		"WMMMMMMMMMMMMMMMMMMMMMMW",
		"WWWWWWWWWWWWWWWWWWWWWWWW",
	}
	dangerZones, crystalNodes := scanSpecialNodes(raw)
	return &GameMap{
		Name:         "Ruines du Noyau",
		Width:        len(raw[0]),
		Height:       len(raw),
		Tiles:        parseTiles(raw),
		DangerZones:  dangerZones,
		CrystalNodes: crystalNodes,
		Warps: []Warp{
			{X: 1, Y: 8, TargetMap: "Canyon de Verre", TargetX: 22, TargetY: 8, Label: "Retour canyon", RequiredQuest: QuestMeetSol},
		},
		NPCs: []NPC{
			{Name: "Gardien du Noyau", Role: "Boss", BossID: "guardian", X: float32(12*tileSize + 16), Y: float32(8*tileSize + 16), Color: rl.NewColor(120, 255, 220, 255), Dialogues: []string{"La matrice t'effacera."}},
		},
		Message: "Sanctuaire énergétique ancien.",
	}
}

// scanSpecialNodes lit une carte texte brute et en extrait automatiquement
// les cases dangereuses et les gisements de cristal
func scanSpecialNodes(raw []string) (map[[2]int]bool, map[[2]int]*CrystalNode) {
	dangerZones := map[[2]int]bool{}
	crystalNodes := map[[2]int]*CrystalNode{}
	for y := 0; y < len(raw); y++ {
		for x := 0; x < len(raw[y]); x++ {
			switch raw[y][x] {
			case 'D':
				dangerZones[[2]int{x, y}] = true
			case 'C':
				crystalNodes[[2]int{x, y}] = &CrystalNode{X: x, Y: y, Active: true}
			}
		}
	}
	return dangerZones, crystalNodes
}

// parseTiles convertit les caractères d'une carte texte en TileType exploitables par le jeu
func parseTiles(rows []string) [][]TileType {
	tiles := make([][]TileType, len(rows))
	for y, row := range rows {
		tiles[y] = make([]TileType, len(row))
		for x, ch := range row {
			switch ch {
			case 'S':
				tiles[y][x] = TileSand
			case 'M':
				tiles[y][x] = TileMetal
			case 'W':
				tiles[y][x] = TileWall
			case 'E':
				tiles[y][x] = TileEnergy
			case 'C':
				tiles[y][x] = TileCrystal
			case 'D':
				tiles[y][x] = TileDanger
			case 'P':
				tiles[y][x] = TilePad
			case 'R':
				tiles[y][x] = TileRoad
			default:
				tiles[y][x] = TileVoid
			}
		}
	}
	return tiles
}

// distance calcule la distance euclidienne entre deux positions 2D
func distance(x1, y1, x2, y2 float32) float32 {
	dx := x2 - x1
	dy := y2 - y1
	return float32(math.Sqrt(float64(dx*dx + dy*dy)))
}

// abs retourne la valeur absolue entière
func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// min retourne le plus petit de deux entiers
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// max retourne le plus grand de deux entiers
func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
