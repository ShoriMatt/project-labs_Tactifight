package main

import (
	"fmt"
	"math"
	"sort"

	rl "github.com/gen2brain/raylib-go/raylib"
)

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
		}
		drawCharacter(a.x, a.y, a.color, facingX, facingY, moving, a.isPlayer)
		if !a.isPlayer {
			rl.DrawText(a.name, int32(a.x)-18, int32(a.y)-34, 8, rl.RayWhite)
		}
	}
}

func drawCharacter(x, y float32, bodyColor rl.Color, facingX, facingY float32, moving bool, hero bool) {
	time := rl.GetTime()
	walkCycle := float32(0)
	legLift := float32(0)
	armSwing := float32(0)
	bodyBob := float32(0)

	if moving {
		walkCycle = float32(math.Sin(float64(time * 8)))
		legLift = float32(math.Abs(math.Sin(float64(time*8)))) * 1.5
		armSwing = -walkCycle * 0.8
		bodyBob = walkCycle * 0.3
	}

	shirt := bodyColor
	if hero {
		shirt = rl.NewColor(220, 70, 70, 255)
	}

	legOffset := float32(2)
	if facingY < 0 {
		legOffset = 1
	}

	y += bodyBob

	shadowY := y + 6
	rl.DrawEllipse(int32(x), int32(shadowY), 6, 3, rl.NewColor(0, 0, 0, 60))

	leftLegOffset := walkCycle * 1.5
	rightLegOffset := -walkCycle * 1.5
	leftLegLift := legLift * 0.5
	rightLegLift := -legLift * 0.5

	rl.DrawRectangleRounded(rl.Rectangle{X: x - 4 + leftLegOffset, Y: y + 7 - leftLegLift, Width: 6, Height: 12 + legOffset}, 0.3, 4, rl.NewColor(60, 60, 80, 255))
	rl.DrawRectangleRounded(rl.Rectangle{X: x + 2 + rightLegOffset, Y: y + 7 - rightLegLift, Width: 6, Height: 12 + legOffset}, 0.3, 4, rl.NewColor(60, 60, 80, 255))
	rl.DrawRectangleRounded(rl.Rectangle{X: x - 5 + leftLegOffset, Y: y + 18 + legOffset - leftLegLift, Width: 8, Height: 4}, 0.4, 4, rl.NewColor(40, 40, 50, 255))
	rl.DrawRectangleRounded(rl.Rectangle{X: x + 1 + rightLegOffset, Y: y + 18 + legOffset - rightLegLift, Width: 8, Height: 4}, 0.4, 4, rl.NewColor(40, 40, 50, 255))

	rl.DrawRectangleRounded(rl.Rectangle{X: x - 8 + armSwing, Y: y - 6, Width: 4, Height: 11}, 0.4, 3, rl.NewColor(215, 190, 170, 255))
	rl.DrawRectangleRounded(rl.Rectangle{X: x + 6 - armSwing, Y: y - 6, Width: 4, Height: 11}, 0.4, 3, rl.NewColor(215, 190, 170, 255))
	rl.DrawCircleV(rl.Vector2{X: x - 6 + armSwing, Y: y + 6}, 2, rl.NewColor(235, 220, 190, 255))
	rl.DrawCircleV(rl.Vector2{X: x + 8 - armSwing, Y: y + 6}, 2, rl.NewColor(235, 220, 190, 255))

	rl.DrawRectangleRounded(rl.Rectangle{X: x - 4, Y: y - 6, Width: 12, Height: 14}, 0.25, 6, shirt)

	headBob := walkCycle * 0.2
	rl.DrawCircleV(rl.Vector2{X: x + 1, Y: y - 10 + headBob}, 6, rl.NewColor(235, 220, 190, 255))

	eyeOffset := float32(0)
	if facingX < -0.2 {
		eyeOffset = -1
	} else if facingX > 0.2 {
		eyeOffset = 1
	}
	rl.DrawCircleV(rl.Vector2{X: x - 1 + eyeOffset, Y: y - 12 + headBob}, 0.8, rl.Black)
	rl.DrawCircleV(rl.Vector2{X: x + 3 + eyeOffset, Y: y - 12 + headBob}, 0.8, rl.Black)
	rl.DrawLine(int32(x), int32(y-8+headBob), int32(x+2), int32(y-8+headBob), rl.NewColor(150, 90, 90, 255))
	rl.DrawTriangle(rl.Vector2{X: x - 5, Y: y - 14 + headBob}, rl.Vector2{X: x + 1, Y: y - 18 + headBob}, rl.Vector2{X: x + 7, Y: y - 14 + headBob}, rl.NewColor(80, 50, 30, 255))

	if hero {
		rl.DrawCircleV(rl.Vector2{X: x, Y: y - 16}, 2, rl.NewColor(255, 230, 90, 150))
		rl.DrawTriangle(rl.Vector2{X: x - 8, Y: y - 2}, rl.Vector2{X: x + 8, Y: y - 2}, rl.Vector2{X: x, Y: y + 4}, rl.NewColor(150, 50, 150, 100))
	}
}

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
	rl.DrawText(fmt.Sprintf("Extracteur %d", g.Player.ExtractorLevel), 780, 44, 18, rl.NewColor(214, 208, 0, 255))

	rl.DrawRectangle(0, screenHeight-100, screenWidth, 100, rl.NewColor(8, 10, 18, 235))
	rl.DrawLine(0, screenHeight-100, screenWidth, screenHeight-100, rl.NewColor(214, 208, 0, 180))
	if g.Interaction != "" {
		rl.DrawText(g.Interaction, 18, int32(screenHeight-88), 22, rl.NewColor(120, 200, 255, 255))
	}
	rl.DrawText("I - Inventaire | Echap - Menu", 830, int32(screenHeight-88), 20, rl.Gray)
	rl.DrawText(g.BottomMessage, 18, int32(screenHeight-54), 22, rl.RayWhite)
	rl.DrawText("OBJECTIF: "+g.objectiveText(), 18, int32(screenHeight-24), 18, rl.NewColor(226, 218, 94, 255))
}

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
	g.drawShopFooter()
}

func (g *Game) drawShopFooter() {
	rl.DrawText(fmt.Sprintf("Or actuel : %d", g.Player.Gold), 300, 495, 26, rl.NewColor(214, 208, 0, 255))
	rl.DrawText("Q - Quitter", 300, 535, 24, rl.Gray)
}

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

func (g *Game) drawBattle() {
	rl.DrawRectangleGradientV(0, 0, screenWidth, screenHeight, rl.NewColor(18, 12, 18, 255), rl.NewColor(55, 30, 25, 255))
	rl.DrawText("TACTIFIGHT - COMBAT", 420, 48, 46, rl.NewColor(214, 208, 0, 255))

	rl.DrawRectangleRounded(rl.Rectangle{X: 120, Y: 180, Width: 400, Height: 280}, 0.05, 8, rl.NewColor(15, 18, 30, 220))
	rl.DrawRectangleRounded(rl.Rectangle{X: 760, Y: 180, Width: 400, Height: 280}, 0.05, 8, rl.NewColor(15, 18, 30, 220))

	drawBattlePortrait(420, 320, rl.NewColor(220, 70, 70, 255), true)
	enemyColor := rl.NewColor(255, 120, 120, 255)
	if g.Enemy.BossID != "" {
		enemyColor = rl.NewColor(255, 80, 140, 255)
	}
	drawBattlePortrait(1060, 320, enemyColor, false)

	rl.DrawText(g.Player.Name, 170, 220, 32, rl.RayWhite)
	rl.DrawText(fmt.Sprintf("PV : %d / %d", g.Player.HP, g.Player.MaxHP), 170, 270, 26, rl.LightGray)
	rl.DrawText(fmt.Sprintf("ATK : %d", g.Player.Attack), 170, 310, 24, rl.LightGray)
	rl.DrawText(fmt.Sprintf("DEF : %d", g.Player.Defense), 170, 340, 24, rl.LightGray)

	rl.DrawText(g.Enemy.Name, 790, 220, 32, enemyColor)
	rl.DrawText(fmt.Sprintf("PV : %d / %d", g.Enemy.HP, g.Enemy.MaxHP), 790, 270, 26, rl.LightGray)
	rl.DrawText(fmt.Sprintf("ATK : %d", g.Enemy.Attack), 790, 310, 24, rl.LightGray)
	rl.DrawText(fmt.Sprintf("DEF : %d", g.Enemy.Defense), 790, 340, 24, rl.LightGray)

	hpBarWidth := float32(200.0)
	hpRatio := float32(g.Player.HP) / float32(g.Player.MaxHP)
	rl.DrawRectangle(170, 250, int32(hpBarWidth), 12, rl.NewColor(100, 100, 100, 255))
	rl.DrawRectangle(170, 250, int32(hpBarWidth*hpRatio), 12, rl.NewColor(50, 200, 50, 255))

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

func drawBattlePortrait(x, y int32, color rl.Color, hero bool) {
	rl.DrawEllipse(x, y+85, 45, 15, rl.NewColor(0, 0, 0, 80))
	bodyColor := color
	if hero {
		bodyColor = rl.NewColor(220, 70, 70, 255)
	} else {
		bodyColor = rl.NewColor(120, 150, 255, 255)
	}

	rl.DrawRectangleRounded(rl.Rectangle{X: float32(x - 35), Y: float32(y - 20), Width: 70, Height: 80}, 0.3, 8, bodyColor)
	rl.DrawRectangleRounded(rl.Rectangle{X: float32(x - 50), Y: float32(y - 10), Width: 15, Height: 45}, 0.4, 6, rl.NewColor(235, 220, 190, 255))
	rl.DrawRectangleRounded(rl.Rectangle{X: float32(x + 35), Y: float32(y - 10), Width: 15, Height: 45}, 0.4, 6, rl.NewColor(235, 220, 190, 255))
	rl.DrawRectangleRounded(rl.Rectangle{X: float32(x - 20), Y: float32(y + 60), Width: 18, Height: 40}, 0.3, 6, rl.NewColor(60, 60, 80, 255))
	rl.DrawRectangleRounded(rl.Rectangle{X: float32(x + 2), Y: float32(y + 60), Width: 18, Height: 40}, 0.3, 6, rl.NewColor(60, 60, 80, 255))
	rl.DrawCircle(x, y-45, 28, rl.NewColor(235, 220, 190, 255))

	eyeColor := rl.Black
	if hero {
		eyeColor = rl.NewColor(50, 100, 200, 255)
	} else {
		eyeColor = rl.NewColor(150, 50, 50, 255)
	}
	rl.DrawCircle(x-8, y-50, 4, eyeColor)
	rl.DrawCircle(x+8, y-50, 4, eyeColor)
	rl.DrawCircle(x-7, y-52, 1, rl.White)
	rl.DrawCircle(x+9, y-52, 1, rl.White)

	if hero {
		rl.DrawCircle(x, y-35, 3, rl.NewColor(200, 50, 50, 255))
		rl.DrawCircle(x-2, y-37, 1, rl.NewColor(235, 220, 190, 255))
		rl.DrawCircle(x+2, y-37, 1, rl.NewColor(235, 220, 190, 255))
	} else {
		rl.DrawLine(x-6, y-35, x+6, y-35, rl.NewColor(150, 50, 50, 255))
	}

	if hero {
		for i := 0; i < 8; i++ {
			angle := float64(i) * 45 * 3.14159 / 180
			starX := x + int32(math.Cos(angle)*35)
			starY := y - 45 + int32(math.Sin(angle)*35)
			rl.DrawCircle(starX, starY, 2, rl.NewColor(255, 230, 90, 200))
		}
		rl.DrawTriangle(rl.Vector2{X: float32(x - 40), Y: float32(y - 15)}, rl.Vector2{X: float32(x + 40), Y: float32(y - 15)}, rl.Vector2{X: float32(x), Y: float32(y + 30)}, rl.NewColor(150, 50, 150, 180))
	} else {
		rl.DrawTriangle(rl.Vector2{X: float32(x - 8), Y: float32(y - 70)}, rl.Vector2{X: float32(x - 4), Y: float32(y - 85)}, rl.Vector2{X: float32(x), Y: float32(y - 70)}, rl.NewColor(100, 20, 20, 255))
		rl.DrawTriangle(rl.Vector2{X: float32(x + 8), Y: float32(y - 70)}, rl.Vector2{X: float32(x + 4), Y: float32(y - 85)}, rl.Vector2{X: float32(x), Y: float32(y - 70)}, rl.NewColor(100, 20, 20, 255))
	}
}

func drawOverlayPanel(title string) {
	rl.DrawRectangle(0, 0, screenWidth, screenHeight, rl.NewColor(0, 0, 0, 120))
	rl.DrawRectangleRounded(rl.Rectangle{X: 220, Y: 140, Width: 840, Height: 460}, 0.04, 10, rl.NewColor(12, 15, 24, 240))
	rl.DrawRectangleRoundedLinesEx(rl.Rectangle{X: 220, Y: 140, Width: 840, Height: 460}, 0.04, 10, 2, rl.NewColor(214, 208, 0, 200))
	rl.DrawText(title, 450, 160, 34, rl.NewColor(214, 208, 0, 255))
}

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

func drawLabelPlate(x, y int, label string) {
	rl.DrawRectangle(int32(x), int32(y), 52, 18, rl.NewColor(15, 18, 30, 210))
	rl.DrawRectangleLines(int32(x), int32(y), 52, 18, rl.NewColor(120, 200, 255, 255))
	rl.DrawText(label, int32(x+4), int32(y+5), 8, rl.RayWhite)
}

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

func drawPortalLocked(x, y, pulse float32) {
	outer := float32(18 + pulse*3)
	rl.DrawCircleLines(int32(x), int32(y), outer, rl.NewColor(180, 120, 120, 210))
	rl.DrawCircleLines(int32(x), int32(y), outer-6, rl.NewColor(255, 180, 180, 180))
	rl.DrawCircleV(rl.Vector2{X: x, Y: y}, outer-10, rl.NewColor(150, 30, 60, 90))
}

func drawRock(x, y int32) {
	rl.DrawCircle(x+12, y+18, 10, rl.NewColor(110, 95, 72, 255))
	rl.DrawCircle(x+22, y+20, 8, rl.NewColor(135, 116, 82, 255))
}

func drawCrystalSpire(x, y int32, color rl.Color) {
	rl.DrawTriangle(rl.Vector2{X: float32(x + 10), Y: float32(y + 26)}, rl.Vector2{X: float32(x + 18), Y: float32(y)}, rl.Vector2{X: float32(x + 28), Y: float32(y + 26)}, color)
}

func drawPillar(x, y int32) {
	rl.DrawRectangle(x+8, y, 16, 30, rl.NewColor(70, 100, 110, 255))
	rl.DrawRectangle(x+4, y+24, 24, 8, rl.NewColor(100, 150, 160, 255))
}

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
