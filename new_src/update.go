package main

import (
	"fmt"

	rl "github.com/gen2brain/raylib-go/raylib"
)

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
	g.drawMenuHelp()
}

func (g *Game) drawMenuHelp() {
	rl.DrawText("Flèches : naviguer", 470, 595, 24, rl.Gray)
	rl.DrawText("Entrée : valider", 495, 625, 24, rl.Gray)
}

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

func (g *Game) disableBossNPC(id string) {
	for _, gm := range g.Maps {
		for i := range gm.NPCs {
			if gm.NPCs[i].BossID == id {
				gm.NPCs[i].Disabled = true
			}
		}
	}
}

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

func (g *Game) isBlocked(tx, ty int) bool {
	if tx < 0 || ty < 0 || tx >= g.CurrentMap.Width || ty >= g.CurrentMap.Height {
		return true
	}
	tile := g.CurrentMap.Tiles[ty][tx]
	return tile == TileWall || tile == TileEnergy || tile == TileVoid
}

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

func (g *Game) isWarpUnlocked(w Warp) bool {
	return g.QuestStage >= w.RequiredQuest
}

func (g *Game) centerCamera() {
	g.Camera.Target = rl.Vector2{X: g.Player.X, Y: g.Player.Y}
	g.Camera.Offset = rl.Vector2{X: screenWidth / 2, Y: screenHeight / 2}
}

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
