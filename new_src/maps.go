package main

import rl "github.com/gen2brain/raylib-go/raylib"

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
		"WMMMMMMMMPPPPRRRRMMMMPPPMW",
		"WMMMMMMMMPPPPRRRRMMMMPPPMW",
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
