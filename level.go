package main

// level.go

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// @todo @reminder Wróć do tego pliku, ogarnij te wszystkie „apply” ponieważ nie powinno to się odpalać przy każdej nowej grze a tylko
// przy wczytywaniu nowe mapy. Ponadto wydaje mi się, że można zmodyfikować też mapy z kampanii, aby się tego w ogóle pozbyć i zapisać przetworzone

// Tworzy nowy przedmiot levelLoader.
func newLevelLoader(drivePath string) *jsonLevelLoader {
	return &jsonLevelLoader{drivePath: drivePath}
}

func initBoard(bState *battleState) {
	for boardColumn := uint8(0); boardColumn < boardMaxX; boardColumn++ {
		for boardRow := uint8(0); boardRow < boardMaxY; boardRow++ {
			// Dostęp do kafelka przez wskaźnik
			currentTile := &bState.Board.tiles[boardColumn][boardRow]

			// Wartości domyślne
			currentTile.x = boardColumn
			currentTile.y = boardRow
			currentTile.textureID = spriteGrassStart
			currentTile.unit = nil
			currentTile.building = nil
			currentTile.visibility = visibilityUnexplored // Na start wszystko czarne (gdy wdrożymy mgłę)

			// Ustawianie przejezdności
			// Granice mapy są nieprzejezdne
			if boardColumn == 0 || boardColumn == boardMaxX-1 || boardRow == 0 || boardRow == boardMaxY-1 {
				currentTile.isWalkable = false
			} else {
				currentTile.isWalkable = true
			}

			currentTile.movementCost = 1.0
		}
	}

	bState.NextUnitID = 1
	bState.NextBuildingID = 1
}

// Stosuje dane z JSON do stanu gry.
func (l *jsonLevelLoader) applyJSONLevel(jsonLevel *jsonLevel, bState *battleState) {
	l.clearGameState(bState)

	// Metadane poziomu
	// @todo: Nigdy nie dodałem CampaignData do battleState, być może trzeba to zmienić!
	bState.CampaignData.DecisionType = jsonLevel.Metadata.DecisionType
	bState.CampaignData.EndCondition = jsonLevel.Metadata.EndType
	bState.CampaignData.TargetType = jsonLevel.Metadata.TargetType
	bState.CampaignData.LevelsMilkLimit = jsonLevel.Metadata.MaxMilk
	bState.CampaignData.GeneratorActive = jsonLevel.Metadata.Generator
	bState.CampaignData.NextLevel = jsonLevel.Metadata.NextLevel
	bState.CampaignData.Name = jsonLevel.Metadata.Name

	// Ustawienie początkowej pozycji kamery
	bState.GameCamera.Target.X = float32(jsonLevel.Metadata.StartPos.X * tileWidth)
	bState.GameCamera.Target.Y = float32(jsonLevel.Metadata.StartPos.Y * tileHeight)

	// Ustawienia SI
	bState.AI.GatherPointX = jsonLevel.AISettings.GatherPoint.X
	bState.AI.GatherPointY = jsonLevel.AISettings.GatherPoint.Y
	bState.AI.PastureX = jsonLevel.AISettings.Pasture.X
	bState.AI.PastureY = jsonLevel.AISettings.Pasture.Y

	// Specjalne miejsca
	// @todo: wywal w osobną metodę/funkcję, bo zaciemnia co się dzieje
	if jsonLevel.SpecialLocations.TransformationPoint != nil {
		bState.CampaignData.TransformationSiteX = jsonLevel.SpecialLocations.TransformationPoint.X
		bState.CampaignData.TransformationSiteY = jsonLevel.SpecialLocations.TransformationPoint.Y
	}

	if jsonLevel.SpecialLocations.VictoryPoint != nil {
		bState.CampaignData.VictoryPointX = jsonLevel.SpecialLocations.VictoryPoint.X
		bState.CampaignData.VictoryPointY = jsonLevel.SpecialLocations.VictoryPoint.Y
	}

	if jsonLevel.SpecialLocations.RescueTarget != nil {
		bState.CampaignData.RescueTargetX = jsonLevel.SpecialLocations.RescueTarget.X
		bState.CampaignData.RescueTargetY = jsonLevel.SpecialLocations.RescueTarget.Y
	}

	// Środowisko oraz palisady
	l.applyTerrain(&jsonLevel.Terrain, bState)

	l.applyBuildings(jsonLevel.Buildings, bState)
	l.applyUnits(jsonLevel.Units, bState)

	// Zasoby graczy
	bState.HumanPlayerState.MaxMilk = jsonLevel.Metadata.MaxMilk
	bState.HumanPlayerState.Milk = jsonLevel.Metadata.MaxMilk
	bState.AIEnemyState.MaxMilk = 1800
	bState.AIEnemyState.Milk = 1800
}

// Wyczyść stan gry.
func (l *jsonLevelLoader) clearGameState(bState *battleState) {
	initBoard(bState)

	// POPRAWKA: Resetujemy długość do 0, ale zachowujemy pojemność (Capacity).
	// Zapobiega to utracie "rezerwacji" 40 miejsc i zbędnym alokacjom.
	bState.Units = bState.Units[:0]
	bState.Buildings = bState.Buildings[:0]
	// Jeśli projectiles są zainicjowane, też je czyścimy
	if bState.Projectiles != nil {
		bState.Projectiles = bState.Projectiles[:0]
	}

	// Zerujemy graczy
	bState.HumanPlayerState.init(bState.PlayerID, 0)
	bState.AIEnemyState.init(bState.AIPlayerID, 0)

	// ZEROWANIE LICZNIKÓW POPULACJI I BUDYNKÓW
	bState.HumanPlayerState.CurrentPopulation = 0
	bState.AIEnemyState.CurrentPopulation = 0
	bState.HumanPlayerState.CurrentBuildings = 0
	bState.AIEnemyState.CurrentBuildings = 0

	bState.CurrentSelection = selectionState{}
	bState.MouseState = mouseStateNormal
	bState.DragContext.IsActive = false

	// Zerowanie liczników animacji
	bState.GrassGrowthCycle = 0
	bState.WaterAnimationFrame = 0
	bState.FireAnimationFrame = 0
	bState.GlobalFrameCounter = 0
	bState.LogicTickCounter = 0
	bState.logicAccumulator = 0

	bState.AI = aiState{}
	bState.AI.MilkGenerationRate = uint16(bState.DifficultyLevel)
}

func configureTile(currentTile *tile, graphicID uint16) {
	currentTile.isWalkable = true
	currentTile.movementCost = 1.0
	// ↓↓↓ Powinienem się zastanowić, co otwarcie deklarować
	// ↓↓↓ bo niektóre wartości są domyślnie ustawiane prawidłowo
	// currentTile.treeState = noTree

	if isWater(graphicID) {
		currentTile.isWalkable = false
	}

	if isRockNonWalkable(graphicID) {
		currentTile.isWalkable = false
	}

	if isDirtRoad(graphicID) {
		currentTile.movementCost = 0.5
	}

	if isTreeStump(graphicID) || isRuin(graphicID) {
		currentTile.isWalkable = false
	}

	if isGadget(graphicID) {
		switch graphicID {
		case spriteGadget02, spriteGadget03, spriteGadget13:
			currentTile.isWalkable = true
		default:
			currentTile.isWalkable = false
		}
	}

	if state, isBurnt, isWalkableOverride := classifyTreeFromTexture(graphicID); state != noTree {
		currentTile.treeState = state
		currentTile.isBurnt = isBurnt
		currentTile.isWalkable = isWalkableOverride
	}
}

// Przekłada tekstury używane w JSON-ie map na stan logiczny kafelka.
// Zwraca następujące informacje: treeState, isBurnt, isWalkable
// Dzięki temu wiemy jednoznacznie co powinno się dziać z drzewem.
func classifyTreeFromTexture(textureID uint16) (treeState, bool, bool) {
	switch textureID {
	// stojące żywe i suche
	case spriteTreeStump00, spriteTreeStump01, spriteTreeStump02, spriteTreeStump03,
		spriteTreeStump04, spriteTreeStump05, spriteDryTreeStump00:
		return treeStraight, false, false
	// stojące spalone
	case spriteTreeBurntStump00, spriteTreeBurntStump01:
		return treeStraight, true, false
	// suche upadające
	case spriteDryLeaningTreeStump:
		return treeLeaning, false, false
	case spriteDryFallingStump:
		return treeFalling, false, false
	case spriteDryFallenTreeStump:
		return treeFell, false, true
	// spalone upadające
	case spriteBurntLeaningTreeStump:
		return treeLeaning, true, false
	case spriteBurntFallingTreeStump:
		return treeFalling, true, false
	case spriteBurntFallenTreeStump:
		return treeFell, true, true
	// jeśli coś nie jest drzewem
	default:
		return noTree, false, true
	}
}

func (l *jsonLevelLoader) applyTerrain(terrain *jsonTerrainData, bState *battleState) {
	// Bezpieczne granice pętli
	maxY := min(len(terrain.Tiles), int(boardMaxY))

	for yAxis := range maxY {
		maxX := min(len(terrain.Tiles[yAxis]), int(boardMaxX))

		for xAxis := range maxX {
			// 1. Pobranie ID
			tileName := terrain.Tiles[yAxis][xAxis]
			graphicID := getID(tileName)

			// 2. Pobranie wskaźnika na kafelek
			tX, tY := uint8(xAxis), uint8(yAxis)
			currentTile := &bState.Board.tiles[tX][tY]

			// 3. Przypisanie grafiki
			currentTile.textureID = graphicID

			// 4. Przetworzenie
			configureTile(currentTile, graphicID)
			// l.spawnPalisade(tX, tY, graphicID, bState)
			if graphicID == spritePalisadeNE {
				bState.createFinishedPalisade(tX, tY)
			}
		}
	}
}

// Sprawdzam nowe podejście do ładowania budynków „normalnych” z plików JSON ponieważ przebudowuję
// funkcje i metody odpowiedzialne za zasadzanie i stawianie ukończonych budynków.
// Ma to na celu naprostowanie architektonicznego bałaganu do którego dopuściłem.
// 04.07.2026
func (l *jsonLevelLoader) applyBuildings(buildingsData []jsonBuildingData, bState *battleState) {
	// dla każdego budynku z jsonowej listy
	for _, bldData := range buildingsData {
		var bldOwnerID PlayerID

		// Ustalamy do kogo należy dany budynek
		// @reminder: jest to założenie na sztywno, że mamy 2 graczy
		switch bldData.Owner {
		case "ENEMY":
			bldOwnerID = bState.AIPlayerID
		case "PLAYER":
			bldOwnerID = bState.PlayerID
		default:
			bldOwnerID = colorNone
		}

		// Tłumaczymy łańcuch znaków z JSON-a na stałe przedstawiające rodzaje budynków w silniku gry.
		// Może się nie udać, bo nie ma gwarancji, że JSON jest prawidłowy!
		// W takim przypadku pomijamy.
		bldType, exists := buildingTypeMap[bldData.Type]
		if !exists {
			continue
		}

		// Pobieramy definicję budynku.
		// Jeśli JSON zawiera nieprawidłowy rodzaj budynku, to się nie uda i zamiast wykrzaczać pomijamy.
		bldStats, ok := buildingDefs[bldType]
		if !ok {
			continue
		}

		// Przeliczenie współrzędnych
		// JSON zawiera współrzędne prawego-dolnego rogu (stary układ).
		// Funkcja init() wymaga Lewego-Górnego rogu (nowy układ).
		// @reminder: @todo: to będzie do wypierdzielenia, gdy ogarnę mapy i edytor
		// być może kiedyś do tego dobrnę xD - 04.07.2026
		topLeftX := bldData.Position.X - bldStats.Width + 1
		topLeftY := bldData.Position.Y - bldStats.Height + 1

		// Sprawdzanie poprawności umiejscowienia budynków.
		// @reminder: znowu sprawdzamy, czy stats, ok := buildingDefs[bType]
		// @reminder: powinno się sprawdząc jedynie, czy mieścimy się w planszy…
		valid, _ := validateConstructionSite(bldType, topLeftX, topLeftY, bState)
		if !valid {
			continue
		}

		// Przesło sprawdzenia, możemy stawiać na planszy
		newBuilding := bState.createFinishedBuilding(bldType, topLeftX, topLeftY, bldOwnerID)
		if newBuilding == nil {
			continue
		}
	}
}

// levelLoader.go - applyUnits - wspaniały i bardzo pouczający komentarz! 04.07.2026.
// Z pewnością w przyszłości będzie wszystko jasne!
func (l *jsonLevelLoader) applyUnits(units []jsonUnitData, bState *battleState) {
	for _, unitData := range units {
		var unitOwnerID PlayerID

		if unitData.Owner == "ENEMY" {
			unitOwnerID = bState.AIPlayerID
		} else {
			unitOwnerID = bState.PlayerID
		}

		uType, exists := unitTypeMap[unitData.Type]
		if !exists {
			continue
		}

		// Tworzymy nową jednostkę
		newUnit := bState.initUnit(uType, unitData.Position.X, unitData.Position.Y, bState.NextUnitID)

		bState.NextUnitID++ // @reminder: będę musiał w końcu zacząć używać bState.NextUnitID
		newUnit.Owner = unitOwnerID

		// Wstawiamy na planszę
		bState.Board.tiles[newUnit.X][newUnit.Y].unit = newUnit

		// Dodajemy do listy jednostek
		bState.Units = append(bState.Units, newUnit)

		// Zliczamy jednostki początkowe
		switch newUnit.Owner {
		case bState.HumanPlayerState.PlayerID:
			bState.HumanPlayerState.CurrentPopulation++
		case bState.AIEnemyState.PlayerID:
			bState.AIEnemyState.CurrentPopulation++
		}
	}
}

// Załaduj poziom
func (l *jsonLevelLoader) loadLevel(levelNum uint8, bState *battleState) error {
	if err := l.loadJSONLevel(levelNum, bState); err == nil {
		return nil
	}
	return fmt.Errorf("nie znaleziono poziomu JSON %d", levelNum)
}

func (l *jsonLevelLoader) loadJSONLevel(levelNum uint8, bState *battleState) error {
	filename := filepath.Join(l.drivePath, "levels_json", fmt.Sprintf("level_%02d.json", levelNum))

	data, err := os.ReadFile(filename)
	if err != nil {
		return fmt.Errorf("nie można wczytać pliku %s: %w", filename, err)
	}

	var jsonLvl jsonLevel
	if err2 := json.Unmarshal(data, &jsonLvl); err2 != nil {
		return fmt.Errorf("błąd parsowania JSON: %w", err2)
	}

	l.applyJSONLevel(&jsonLvl, bState)

	return nil
}

// Waliduj pozycję kamery
func (l *jsonLevelLoader) validateScreenPosition(bState *battleState) {
	// Ile kafelków mieści się na ekranie (wirtualnym)
	tilesVisibleX := virtualScreenWidth / uint16(tileWidth)   // 640/16 = 40
	tilesVisibleY := virtualScreenHeight / uint16(tileHeight) // 400/14 = 28

	// Konwersja celu kamery z pikseli na kafelki
	cameraTargetTileX := uint8(bState.GameCamera.Target.X / float32(tileWidth))
	cameraTargetTileY := uint8(bState.GameCamera.Target.Y / float32(tileHeight))

	// Minimalne i maksymalne pozycje celu kamery (w kafelkach), tak żeby kamera nie wyszła poza mapę
	// Cel kamery to środek ekranu. Offset kamery to środek ekranu wirtualnego (320, 200).
	// Więc min target to środek ekranu, a max target to (rozmiar mapy - połowa ekranu).
	minTargetTileX := uint8(tilesVisibleX / 2)
	minTargetTileY := uint8(tilesVisibleY / 2)
	maxTargetTileX := boardMaxX - uint8(tilesVisibleX/2)
	maxTargetTileY := boardMaxY - uint8(tilesVisibleY/2)

	// Korekta pozycji celu kamery
	if cameraTargetTileX < minTargetTileX {
		cameraTargetTileX = minTargetTileX
	}
	if cameraTargetTileY < minTargetTileY {
		cameraTargetTileY = minTargetTileY
	}
	if cameraTargetTileX > maxTargetTileX {
		cameraTargetTileX = maxTargetTileX
	}
	if cameraTargetTileY > maxTargetTileY {
		cameraTargetTileY = maxTargetTileY
	}

	// Zaktualizuj cel kamery w pikselach
	bState.GameCamera.Target.X = float32(cameraTargetTileX * tileWidth)
	bState.GameCamera.Target.Y = float32(cameraTargetTileY * tileHeight)
}

// initBattle - metoda LevelLoader która inicjuje bitwę z ProgramState.
func (l *jsonLevelLoader) initBattle(levelNumber uint8, bState *battleState) error {
	// @todo: przekaż poziom trudności do „battlestate”!!

	initBoard(bState)

	if err := l.loadLevel(levelNumber, bState); err != nil {
		return fmt.Errorf("nie można załadować poziomu %d: %w", levelNumber, err)
	}

	processMapTiles(bState)
	l.validateScreenPosition(bState)

	return nil
}
