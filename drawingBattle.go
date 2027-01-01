package main

// drawingBattle.go

// @todo: OPTYMALIZACJA PAMIĘCI. Obecnie w pętli rysowania tworzone są nowiuśkie obiekty.
// (rl.NewRectangle, rl.NewVector2), co powoduje wzrost zużycia RAMu.
// Docelowo należy wprowadzić pre-alokowane zmienne robocze na wzór programState
// RenderSourceRect rl.Rectangle
// RenderDestRect   rl.Rectangle
// RenderOrigin     rl.Vector2
// zamiast tworzyć je w każdej klatce.

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// === PRZETWARZANIE MAPY ===

func applyRoadProcessing(x, y uint8, board *boardData) {
	var mask uint8

	if y > 0 && isDirtRoad(board.tiles[x][y-1].textureID) {
		mask |= 1
	}

	if x < boardMaxX-1 && isDirtRoad(board.tiles[x+1][y].textureID) {
		mask |= 2
	}

	if y < boardMaxY-1 && isDirtRoad(board.tiles[x][y+1].textureID) {
		mask |= 4
	}

	if x > 0 && isDirtRoad(board.tiles[x-1][y].textureID) {
		mask |= 8
	}

	var finalSprite uint16

	switch mask {
	case 0:
		finalSprite = spriteRoadLU // lewo-góra @reminder: to raczej nie powinno być możliwe
	case 1:
		finalSprite = spriteRoadU // góra
	case 2:
		finalSprite = spriteRoadR // prawo
	case 3:
		finalSprite = spriteRoadRU // góra-prawo
	case 4:
		finalSprite = spriteRoadD // dół
	case 5:
		finalSprite = spriteRoadUD // góra-dół
	case 6:
		finalSprite = spriteRoadRD // prawy-dół
	case 7:
		finalSprite = spriteRoadRUD // prawo-góra-dół
	case 8:
		finalSprite = spriteRoadL // lewo
	case 9:
		finalSprite = spriteRoadLU // lewo-góra
	case 10:
		finalSprite = spriteRoadLR // lewo-prawo
	case 11:
		finalSprite = spriteRoadLRU // lewo-prawo-góra
	case 12:
		finalSprite = spriteRoadLD // lewo-dół
	case 13:
		finalSprite = spriteRoadLUD // lewo-góra-dół
	case 14:
		finalSprite = spriteRoadLRD // lewo-prawo-dół
	case 15:
		finalSprite = spriteRoadLRUD // lewo-prawo-góra-doł
	}

	board.tiles[x][y].textureID = finalSprite
}

func refreshRoadTile(x, y int, board *boardData) {
	if x < 0 || x >= int(boardMaxX) || y < 0 || y >= int(boardMaxY) {
		return
	}

	if isDirtRoad(board.tiles[x][y].textureID) {
		applyRoadProcessing(uint8(x), uint8(y), board)
	}
}

func applyPalisadeProcessing(x, y uint8, board *boardData) {
	var mask uint8

	if y > 0 && isPalisade(board.tiles[x][y-1].textureID) {
		mask |= 1
	}

	if x < boardMaxX-1 && isPalisade(board.tiles[x+1][y].textureID) {
		mask |= 2
	}

	if y < boardMaxY-1 && isPalisade(board.tiles[x][y+1].textureID) {
		mask |= 4
	}

	if x > 0 && isPalisade(board.tiles[x-1][y].textureID) {
		mask |= 8
	}

	// Mapujemy maskę na konkretne ID z assets_ids.go lub offset
	newID := spritePalisadeStart

	switch mask {
	case 0, 3:
		newID = spritePalisadeNE // 266
	case 1, 4, 5:
		newID = spritePalisadeV // 267
	case 2, 8, 10:
		newID = spritePalisadeH // 271 (266+5)
	case 6:
		newID = spritePalisadeStart + 2 // 268
	case 7:
		newID = spritePalisadeStart + 3 // 269
	case 9:
		newID = spritePalisadeStart + 4 // 270
	case 11:
		newID = spritePalisadeStart + 6 // 272
	case 12:
		newID = spritePalisadeStart + 7 // 273
	case 13:
		newID = spritePalisadeStart + 8 // 274
	case 14:
		newID = spritePalisadeStart + 9 // 275
	case 15:
		newID = spritePalisadeStart + 10 // 276
	}

	board.tiles[x][y].textureID = newID
}

func processMapTiles(bState *battleState) {
	// Tworzymy snapshot TextureID, aby uniknąć efektów ubocznych podczas iteracji
	var snapshot [boardMaxX][boardMaxY]uint16

	for x := uint8(0); x < boardMaxX; x++ {
		for y := uint8(0); y < boardMaxY; y++ {
			snapshot[x][y] = bState.Board.tiles[x][y].textureID
		}
	}

	for y := uint8(0); y < boardMaxY; y++ {
		for x := uint8(0); x < boardMaxX; x++ {
			id := bState.Board.tiles[x][y].textureID

			switch {
			case isDirtRoad(id):
				applyRoadProcessing(x, y, bState.Board)
			case isPalisade(id):
				applyPalisadeProcessing(x, y, bState.Board)
			case isWater(id):
				applyWaterProcessing(x, y, bState.Board, snapshot)
			}
		}
	}

	makeGrassVariations(bState)
}

func applyWaterProcessing(x, y uint8, board *boardData, snapshot [boardMaxX][boardMaxY]uint16) {
	currentTile := board.tiles[x][y].textureID
	if !isWater(currentTile) {
		return
	}

	var mask uint8 = 0

	if y > 0 && isWaterOrBridgeForMasking(snapshot[x][y-1]) {
		mask |= 1
	}

	if x < boardMaxX-1 && isWaterOrBridgeForMasking(snapshot[x+1][y]) {
		mask |= 2
	}

	if y < boardMaxY-1 && isWaterOrBridgeForMasking(snapshot[x][y+1]) {
		mask |= 4
	}

	if x > 0 && isWaterOrBridgeForMasking(snapshot[x-1][y]) {
		mask |= 8
	}

	newID := uint16(0)

	switch mask {
	case 0:
		newID = 60
	case 1:
		newID = spriteWaterStart + uint16(8)
	case 3:
		newID = spriteWaterStart + uint16(0)
	case 4:
		newID = spriteWaterStart + uint16(8)
	case 5:
		newID = spriteWaterStart + uint16(8)
	case 6:
		newID = spriteWaterStart + uint16(1)
	case 7:
		newID = spriteWaterStart + uint16(2)
	case 8:
		newID = spriteWaterStart + uint16(8)
	case 9:
		newID = spriteWaterStart + uint16(3)
	case 10:
		newID = spriteWaterStart + uint16(8)
	case 11:
		newID = spriteWaterStart + uint16(4)
	case 12:
		newID = spriteWaterStart + uint16(5)
	case 13:
		newID = spriteWaterStart + uint16(6)
	case 14:
		newID = spriteWaterStart + uint16(7)
	case 15:
		newID = spriteWaterStart + uint16(8)
		if x > 0 && y > 0 && isLandOrOther(snapshot[x-1][y-1]) {
			newID = spriteWaterStart + uint16(9)
		}

		if x < boardMaxX-1 && y > 0 && isLandOrOther(snapshot[x+1][y-1]) {
			newID = spriteWaterStart + uint16(10)
		}

		if x < boardMaxX-1 && y < boardMaxY-1 && isLandOrOther(snapshot[x+1][y+1]) {
			newID = spriteWaterStart + uint16(11)
		}

		if x > 0 && y < boardMaxY-1 && isLandOrOther(snapshot[x-1][y+1]) {
			newID = spriteWaterStart + uint16(12)
		}
	case 2:
		// Przypadek teoretycznie możliwy, ale nie ma dla niego tektury
		newID = 999 // @todo: ten przypadek powinien być ręcznie usunięty z każdej mapy
	}

	board.tiles[x][y].textureID = newID
}

func calculateWaterTileID(x, y uint8, board *boardData) uint16 {
	var mask uint8

	if isWaterOrBridgeForMasking(board.tiles[x][y-1].textureID) {
		mask |= 1
	}

	if x < boardMaxX-1 && isWaterOrBridgeForMasking(board.tiles[x+1][y].textureID) {
		mask |= 2
	}

	if y < boardMaxY-1 && isWaterOrBridgeForMasking(board.tiles[x][y+1].textureID) {
		mask |= 4
	}

	if isWaterOrBridgeForMasking(board.tiles[x-1][y].textureID) {
		mask |= 8
	}

	newID := uint16(0)

	switch mask {
	case 0:
		newID = 60
	case 1:
		newID = spriteWaterStart + uint16(8)
	case 3:
		newID = spriteWaterStart + uint16(0)
	case 4:
		newID = spriteWaterStart + uint16(8)
	case 5:
		newID = spriteWaterStart + uint16(8)
	case 6:
		newID = spriteWaterStart + uint16(1)
	case 7:
		newID = spriteWaterStart + uint16(2)
	case 8:
		newID = spriteWaterStart + uint16(8)
	case 9:
		newID = spriteWaterStart + uint16(3)
	case 10:
		newID = spriteWaterStart + uint16(8)
	case 11:
		newID = spriteWaterStart + uint16(4)
	case 12:
		newID = spriteWaterStart + uint16(5)
	case 13:
		newID = spriteWaterStart + uint16(6)
	case 14:
		newID = spriteWaterStart + uint16(7)
	case 15:
		newID = spriteWaterStart + uint16(8)
		// Sprawdzenie narożników (diagonale)
		if x > 0 && y > 0 && isLandOrOther(board.tiles[x-1][y-1].textureID) {
			newID = spriteWaterStart + uint16(9)
		}

		if x < boardMaxX-1 && y > 0 && isLandOrOther(board.tiles[x+1][y-1].textureID) {
			newID = spriteWaterStart + uint16(10)
		}

		if x < boardMaxX-1 && y < boardMaxY-1 && isLandOrOther(board.tiles[x+1][y+1].textureID) {
			newID = spriteWaterStart + uint16(11)
		}

		if x > 0 && y < boardMaxY-1 && isLandOrOther(board.tiles[x-1][y+1].textureID) {
			newID = spriteWaterStart + uint16(12)
		}
	case 2:
		// Przypadek teoretycznie możliwy, ale nie ma dla niego tekstury
		newID = 999 // @todo: ten przypadek powinien być ręcznie usunięty z każdej mapy
	}

	return newID
}

// @reminder: być może to w czymś pomoże.
var (
	sharedOrigin   = rl.NewVector2(0, 0)
	sharedSrcRect  rl.Rectangle
	sharedDestRect rl.Rectangle
)

func drawSprite(assets *assetManager, id uint16, destX, destY float32, ownerColor PlayerID) {
	// 1. Walidacja ID
	if id >= maxSpriteID {
		return
	}

	// 2. Pobranie definicji
	// @reminder: 1% czasu działania funkcji
	def := spriteRegistry[id]
	if def.cropWidth == 0 {
		return // Pusty wpis (np. ID 0)
	}

	// 3. Pobranie Tekstury
	// @reminder: 10% czasu działania funkcji, 4% całości
	tex := assets.getAtlas(def.atlasID, ownerColor)
	if tex.ID == 0 {
		return // Zabezpieczenie przed brakiem atlasu
	}

	// 4. Obliczenie Prostokąta Źródłowego
	srcW := float32(def.cropWidth)

	if def.flipX {
		srcW = -srcW // Raylib obsługuje zwierciadlane odbicie przez ujemną szerokość
	}

	sharedSrcRect.X = float32(def.cropX)
	sharedSrcRect.Y = float32(def.cropY)

	sharedSrcRect.Height = float32(def.cropHeight)
	// @reminder: 1% czasu działania funkcji
	if def.flipX {
		sharedSrcRect.Width = -float32(def.cropWidth)
	} else {
		sharedSrcRect.Width = float32(def.cropWidth)
	}

	// 5. Obliczenie Pozycji Docelowej z uwzględnieniem offsetów
	sharedDestRect.X = destX + float32(def.offX)
	sharedDestRect.Y = destY + float32(def.offY)
	sharedDestRect.Width = float32(def.cropWidth)
	sharedDestRect.Height = float32(def.cropHeight)

	// 6. Rysowanie
	// to się zmienia↓↓↓↓ ↓↓współdzielone↓↓więc nie zaśmiecam↓↓↓↓ ↓↓nic więcej↓↓ nie zrobię z tym
	rl.DrawTexturePro(tex, sharedSrcRect, sharedDestRect, sharedOrigin, 0, rl.White)
}

func drawSpriteEx(id uint16, destX, destY float32, ownerColor PlayerID, tint rl.Color, pState *programState) {
	if id >= maxSpriteID {
		return
	}

	def := spriteRegistry[id]

	if def.cropWidth == 0 {
		return // Pusty wpis
	}

	// Pobieramy atlas z managera
	tex := pState.Assets.getAtlas(def.atlasID, ownerColor)

	// Logika flipX i Offsetów z definicji
	srcW := float32(def.cropWidth)

	if def.flipX {
		srcW = -srcW
	}

	sharedSrcRect.X = float32(def.cropX)
	sharedSrcRect.Y = float32(def.cropY)
	sharedSrcRect.Height = float32(def.cropHeight)
	if def.flipX {
		sharedSrcRect.Width = -float32(def.cropWidth)
	} else {
		sharedSrcRect.Width = float32(def.cropWidth)
	}

	// Stosujemy offsety z SpriteDef
	sharedDestRect.X = destX + float32(def.offX)
	sharedDestRect.Y = destY + float32(def.offY)
	sharedDestRect.Width = float32(def.cropWidth)
	sharedDestRect.Height = float32(def.cropHeight)

	rl.DrawTexturePro(tex, sharedSrcRect, sharedDestRect, rl.NewVector2(0, 0), 0, tint)
}

func drawFrameCorners(x, y, width, height, cLen float32, frameColor rl.Color) {
	// lewy góry narożnik
	rl.DrawLineEx(rl.NewVector2(x, y), rl.NewVector2(x+cLen, y), cornerThickness, frameColor)
	rl.DrawLineEx(rl.NewVector2(x, y), rl.NewVector2(x, cLen+y), cornerThickness, frameColor)
	// prawy górny narożnik
	rl.DrawLineEx(rl.NewVector2(x+width, y), rl.NewVector2(x+width-cLen, y), cornerThickness, frameColor)
	rl.DrawLineEx(rl.NewVector2(x+width, y), rl.NewVector2(x+width, cLen+y), cornerThickness, frameColor)
	// lewy dolny narożnik
	rl.DrawLineEx(rl.NewVector2(x, y+height), rl.NewVector2(x+cLen, y+height), cornerThickness, frameColor)
	rl.DrawLineEx(rl.NewVector2(x, y+height), rl.NewVector2(x, y+height-cLen), cornerThickness, frameColor)
	// prawy dolny narożnik
	rl.DrawLineEx(rl.NewVector2(x+width, y+height), rl.NewVector2(x+width-cLen, y+height), cornerThickness, frameColor)
	rl.DrawLineEx(rl.NewVector2(x+width, y+height), rl.NewVector2(x+width, y+height-cLen), cornerThickness, frameColor)
}

func drawBuildingSelectionFrame(bld *building, rect rl.Rectangle, bState *battleState) {
	var cLen float32

	if bld.Type != buildingPalisade {
		cLen = cornerLenBuilding
	} else {
		cLen = cornerLenPalisade
	}

	var frameColor rl.Color

	if bld.Owner == bState.PlayerID {
		frameColor = friendlyFrameColor
	} else {
		frameColor = enemyFrameColor
	}

	drawFrameCorners(rect.X, rect.Y, rect.Width, rect.Height, cLen, frameColor)
}

func drawBuildingCapacity(bld *building, rect rl.Rectangle) {
	if bld.MaxFood == 0 {
		return
	}

	baseX := int32(rect.X) + capacityMarginX
	baseY := int32(rect.Y) + int32(rect.Height) - capacityReactH - capacityMarginY
	step := capacityRectW + capacityMarginX

	for i := range bld.MaxFood {
		x := baseX + int32(i)*step
		color := rl.DarkGray

		if i < bld.Food {
			color = rl.Gold
		}

		rl.DrawRectangle(x, baseY, capacityRectW, capacityReactH, color)
	}
}

func drawBuildingHealthBar(bld *building, rect rl.Rectangle) {
	barY := int32(rect.Y) + buildingHealthBarMarginY
	rl.DrawRectangle(int32(rect.X), barY, int32(rect.Width), healthBarHeight, rl.Red)

	fillWidth := int32(float32(int32(rect.Width)) * (float32(bld.HP) / float32(bld.MaxHP)))
	rl.DrawRectangle(int32(rect.X), barY, fillWidth, healthBarHeight, rl.Green)
}

// @todo: Stwórz strukturę BuildingUIData zawierającą tylko dane potrzebne do rysowania
// (prostokąt, HP, Food, isSelected, isOwnedByHuman). Przekazywać ją przez wartość zamiast *building i *bState.
// Logikę przeliczania kafelków na piksele przenieść do drawBuildingsInterfaces.
func drawBuildingInterface(bld *building, bState *battleState) {
	minX := bld.OccupiedTiles[0].X
	minY := bld.OccupiedTiles[0].Y

	var widthTiles, heightTiles uint8

	switch bld.Type {
	case buildingBridge, buildingPalisade:
		widthTiles = 1
		heightTiles = 1
	default:
		widthTiles = regularBuildingSize
		heightTiles = regularBuildingSize
	}

	buildingRect := rl.Rectangle{
		X:      float32(minX) * float32(tileWidth),
		Y:      float32(minY) * float32(tileHeight),
		Width:  float32(widthTiles) * float32(tileWidth),
		Height: float32(heightTiles) * float32(tileHeight),
	}

	isBuildingSelected := bState.CurrentSelection.selection.Kind == targetBuilding &&
		bState.CurrentSelection.selection.ID == uint(bld.ID)
	// Jeśli zaznaczymy budynek to trzeba narysować ramkę, aby gracz wiedział
	// który obiekt został wybrany.
	if isBuildingSelected {
		drawBuildingSelectionFrame(bld, buildingRect, bState)

		// @todo: tutaj mamy bState.PlayerID, które raczej jest złym podejściem
		//        powinienem to zmienić na jakieś getPlayerState, czy coś podobnego
		//        W ten sposób ujednolicę podejście w kodzie.
		if bld.Owner == bState.PlayerID && !bld.IsUnderConstruction {
			drawBuildingCapacity(bld, buildingRect)
		}
	}

	// Rysowanie paska życia
	if (bld.HP < bld.MaxHP || isBuildingSelected) && bld.HP != 0 {
		drawBuildingHealthBar(bld, buildingRect)
	}
}

func drawBuildingsInterfaces(bState *battleState) {
	for _, currentBuilding := range bState.Buildings {
		// zabezpieczenie przed budynkiem bez zajętych kafelków jest zbędne↓↓↓
		if !currentBuilding.Exists || len(currentBuilding.OccupiedTiles) == 0 {
			continue
		}

		drawBuildingInterface(currentBuilding, bState)
	}
}

// === RYSOWANIE JEDNOSTEK I POCISKÓW ===

// Przelicza na podstawie rodzaju jednostki jaką klatkę uruchomienia wybrać?
// Nie jestem pewien.
func calculateSpriteFrame(u *unit) uint8 {
	// @reminder: @todo: to jest dosłownie unitType tylko jako wartość liczbowa.
	//     mogę to przepisać i robić zwykłe rzutowanie.
	typeIndex := u.Type.getLegacyUnitIndex()
	delay := u.Delay

	delay = max(delay, minPhaseDelay)
	delay = min(delay, maxPhaseDelay)
	frame := spriteFrameByUnitTypeAndDelay[typeIndex][delay]

	if u.AnimationType != animationFight {
		return frame
	}

	triggerHit := uint16(spriteFrameByUnitTypeAndDelay[typeIndex][17])
	triggerReturn := uint16(spriteFrameByUnitTypeAndDelay[typeIndex][18])

	if delay > triggerHit {
		frame = 3
	}

	if delay <= triggerHit && delay > triggerReturn {
		frame = 4
	}

	if delay <= triggerReturn {
		frame = 1
		if u.Type == unitCow {
			frame = 0
		}
	}

	return frame
}

func drawProjectiles(bState *battleState, ps *programState) {
	for _, p := range bState.Projectiles {
		if p.Exists {
			drawSingleProjectile(p, bState.LogicTickCounter, ps)
		}
	}
}

func drawGhostlySprite(spriteID uint16, x, y float32, phase1, phase2 float64, tickCounter uint32, ps *programState) {
	// 1. Pobranie definicji duszka z atlasu
	if spriteID >= maxSpriteID {
		return
	}

	def := spriteRegistry[spriteID]
	if def.cropWidth == 0 {
		return
	}

	texture := ps.Assets.getAtlas(def.atlasID, colorNone)
	if texture.ID == 0 {
		return
	}

	// 2. Wodotryski
	t := float64(tickCounter) * ghostWobbleTimeScale
	wave := math.Sin(t*0.25+phase1) + 0.5*math.Sin(t*0.33+phase2)
	pulse := float32(0.6 + 0.4*(0.5+0.5*wave))
	wobbleX := float32(2.0 * math.Sin(t*0.4+phase1*1.1))
	wobbleY := float32(2.0 * math.Cos(t*0.4+phase1*1.1))
	alpha := 0.6 + 0.4*float32(math.Sin(t*0.35+(phase1+phase2)*0.5))
	tint := rl.Fade(rl.White, alpha)

	// 3. Wycięcie duszka z atlasu (w tym zwierciadlane odbicie)
	srcRect := rl.Rectangle{}
	srcRect.X = float32(def.cropX)
	srcRect.Y = float32(def.cropY)
	srcRect.Height = float32(def.cropHeight)
	if def.flipX {
		srcRect.Width = -float32(def.cropWidth)
	} else {
		srcRect.Width = float32(def.cropWidth)
	}

	// 4. Pozycjonowanie
	centerX := x + float32(def.offX) + wobbleX + float32(def.cropWidth)
	centerY := y + float32(def.offY) + wobbleY + float32(def.cropHeight)

	// 5. Umiejscowienie i skalowanie
	destW := float32(def.cropWidth) * pulse
	destH := float32(def.cropHeight) * pulse

	destRect := rl.Rectangle{}
	destRect.X = centerX - destW*0.5
	destRect.Y = centerY - destH*0.5
	destRect.Width = destW
	destRect.Height = destH

	// 6. Ustawienie punktu obrotu/skalowania
	origin := rl.Vector2{}
	origin.X = destW * 0.5
	origin.Y = destH * 0.5

	// 7. Rysujemy
	rl.DrawTexturePro(texture, srcRect, destRect, origin, 0, tint)
}

func drawSingleProjectile(p *projectile, tickCounter uint32, ps *programState) {
	if p.Kind != missileGhost {
		drawSpriteEx(p.Sprite, p.X, p.Y, colorRed, rl.White, ps)
	} else {
		drawGhostlySprite(p.Sprite, p.X, p.Y, p.Phase1, p.Phase2, tickCounter, ps)
	}
}

// @todo: być może warto połączyć logikę rysowania paska HP budynków i jednostek?
func drawUnitHealthBar(screenX, screenY int32, unit *unit) {
	// Wskaźnik MaxHP jednostki
	barW := int32(tileWidth)
	barY := screenY - 3
	rl.DrawRectangle(screenX, barY, barW, healthBarHeight, rl.Red)

	// Wskaźnik bieżącego HP jednostki →
	fillWidth := int32(float32(barW) * (float32(unit.HP) / float32(unit.MaxHP)))
	rl.DrawRectangle(screenX, barY, fillWidth, healthBarHeight, rl.Green)
}

func drawManaBar(screenX, screenY int32, unit *unit) {
	barW, barH := int32(1), int32(tileHeight)
	barX := screenX + int32(tileWidth) + 1
	barY := screenY

	// Wypełnienie wskazujące na poziom many
	manaPercent := float32(unit.Mana) / float32(unit.MaxMana)
	fillH := int32(float32(barH) * manaPercent)

	// Rysujemy ↑
	newY := (barY + barH) - fillH
	rl.DrawRectangle(barX, newY, barW, fillH, rl.Blue)
}

func drawExperienceBar(screenX, screenY int32, unit *unit) {
	barW, barH := int32(1), int32(tileHeight)
	barX := screenX - 2 // nie dodaję szerokości kafelka ponieważ chcę mieć pasek po lewej
	barY := screenY

	// Wypełnienie wskazujące na poziom doświadczenia
	experiencePercent := float32(unit.Experience) / float32(experienceCap) // @reminder: sprawdź ile to maxExp!
	fillH := int32(float32(barH) * experiencePercent)

	// Rysujemy ↑
	newY := (barY + barH) - fillH
	rl.DrawRectangle(barX, newY, barW, fillH, rl.Gold)
}

func drawMilkBar(screenX, screenY int32, unit *unit) {
	barW, barH := int32(1), int32(tileHeight)
	barX := screenX + int32(tileWidth) + 1
	barY := screenY

	// Wypełnienie wskazujące na poziom many
	milkPercent := float32(unit.Udder) / float32(fullUdderAmount)
	fillH := int32(float32(barH) * milkPercent)

	// Rysujemy ↑
	newY := (barY + barH) - fillH
	rl.DrawRectangle(barX, newY, barW, fillH, rl.White)
}

// @reminder: @todo: rysowanie ramki powinno uwzględniać fakt, że jednostka
// jest stopniowo przesuwana na ekranie za pomocą „legacyShift”. Bez tego
// duszek jednostki płynnie przechodzi z kafelka na kafelek a ramka przeskakuje.
func drawUnitSelectionFrame(selectedUnit *unit, bState *battleState) {
	x := float32(selectedUnit.X) * float32(tileWidth)
	y := float32(selectedUnit.Y) * float32(tileHeight)

	if selectedUnit.Owner == bState.PlayerID {
		drawFrameCorners(x, y, float32(tileWidth), float32(tileHeight), cornerLenUnit, friendlyFrameColor)
	} else {
		drawFrameCorners(x, y, float32(tileWidth), float32(tileHeight), cornerLenUnit, enemyFrameColor)
	}
}

// Odpowiada za rysowanie nakładek (ramka, pasek życia itd.) jednostkom widocznym na ekranie.
func drawUnitsInterfaces(startX, startY, endX, endY uint8, bState *battleState) {
	for _, renderUnit := range bState.Units {
		if renderUnit.Exists &&
			renderUnit.Y >= startY && renderUnit.Y < endY &&
			renderUnit.X >= startX && renderUnit.X < endX {
			drawUnitInterface(renderUnit, bState)
		}
	}
}

func drawUnitInterface(renderUnit *unit, bState *battleState) {
	screenX := int32(renderUnit.X) * int32(tileWidth)
	screenY := int32(renderUnit.Y) * int32(tileHeight)

	isUnitSelected := renderUnit.IsSelected ||
		(bState.CurrentSelection.selection.Kind == targetUnit &&
			bState.CurrentSelection.selection.ID == uint(renderUnit.ID))

	if isUnitSelected {
		drawUnitSelectionFrame(renderUnit, bState)
		drawUnitHealthBar(screenX, screenY, renderUnit)

		// @reminder: pracuję nad tym w tej chwili - 19.05.2026
		drawExperienceBar(screenX, screenY, renderUnit)

		if renderUnit.MaxMana > 0 {
			drawManaBar(screenX, screenY, renderUnit)
		}

		// @reminder: Porównanie właściciela do colorRed jest najprostszym sposobem
		// na sprawdzenie, czy to jednostka gracza. Później będę ujednolicać
		// podejście w reszcie kodu.
		if renderUnit.Type == unitCow && renderUnit.Owner == colorRed {
			drawMilkBar(screenX, screenY, renderUnit)
		}
	}
}

// === LOGIKA KAMERY I EKRANU ===

func setupGameCamera(bState *battleState, ps *programState) {
	bState.GameCamera = rl.NewCamera2D(
		// Offset: środek widoku gry (DYNAMICZNY)
		rl.NewVector2(
			ps.GameViewWidth/2.0,
			ps.VirtualHeight/2.0,
		),
		// Target: środek świata (lub inna pozycja startowa)
		rl.NewVector2(
			ps.GameViewWidth/2.0,
			ps.VirtualHeight/2.0,
		),
		0.0,
		1.0,
	)
}

func drawBattleScene(bState *battleState) {
	rl.BeginScissorMode(0, 0, int32(gameViewVirtualWidth), int32(virtualScreenHeight))
	rl.BeginMode2D(bState.GameCamera)
	rl.EndMode2D()
	rl.EndScissorMode()
}

func isMouseOverUI(virtualPos rl.Vector2, pState *programState) bool {
	return virtualPos.X >= pState.GameViewWidth
}

// Dobiera barwy dla mapy na podstawie zawartości kafelka.
//
//nolint:cyclop
func getMapColor(tileID uint16) rl.Color {
	switch {
	case isGrassOrGadget(tileID):
		return rl.Green
	case isRockNonWalkable(tileID):
		return rl.DarkGray
	case tileID == spriteRock12:
		return rl.LightGray
	case isTree(tileID):
		return rl.DarkGreen
	case isWater(tileID):
		return rl.DarkBlue
	case tileID == spriteEffectHeal00 || tileID == spriteEffectHeal01:
		return rl.Blue
	case isPalisade(tileID):
		return rl.Brown
	case isPath(tileID):
		return rl.DarkBrown
	case isRuin(tileID):
		return rl.Black
	case isDryEarth(tileID):
		return rl.Beige
	default:
		return rl.Pink
	}
}

func getCameraWorldViewRect(camera rl.Camera2D, virtualScreenWidth, virtualScreenHeight float32) rl.Rectangle {
	topLeftScreen := rl.NewVector2(0, 0)
	bottomRightScreen := rl.NewVector2(virtualScreenWidth, virtualScreenHeight)
	topLeftWorld := rl.GetScreenToWorld2D(topLeftScreen, camera)
	bottomRightWorld := rl.GetScreenToWorld2D(bottomRightScreen, camera)
	worldWidth := bottomRightWorld.X - topLeftWorld.X
	worldHeight := bottomRightWorld.Y - topLeftWorld.Y

	return rl.NewRectangle(topLeftWorld.X, topLeftWorld.Y, worldWidth, worldHeight)
}

func drawSoil(startX, startY, endX, endY uint8, bState *battleState, pState *programState) {
	for yAxis := startY; yAxis < endY; yAxis++ {
		for xAxis := startX; xAxis < endX; xAxis++ {
			currentTile := &bState.Board.tiles[xAxis][yAxis]
			texID := currentTile.textureID
			xPos := float32(xAxis) * float32(tileWidth)
			yPos := float32(yAxis) * float32(tileHeight)

			if isDryEarth(texID) {
				drawSprite(pState.Assets, spriteGrass00, xPos, yPos, colorNone)

				continue
			}

			if currentTile.isGrazed {
				drawSprite(pState.Assets, texID, xPos, yPos, colorNone)
				drawSprite(pState.Assets, uint16(currentTile.grazedOverlayID), xPos, yPos, colorNone)

				continue
			}

			// Rysowanie trawy pod kapliczkami, miejscem zwycięstwa oraz drzewami.
			if isSpecialTile(texID) || currentTile.isTree() || currentTile.isFallingTree() {
				drawSprite(pState.Assets, spriteGrass00, xPos, yPos, colorNone)
			}

			if isCompletedBridge(texID) || texID == spriteBridgeConstruction {
				waterBaseID := calculateWaterTileID(xAxis, yAxis, bState.Board)

				if waterBaseID == 999 {
					waterBaseID = spriteWaterMiddle
				}

				animationOffset := bState.WaterAnimationFrame * 13
				drawSprite(pState.Assets, waterBaseID+animationOffset, xPos, yPos, colorNone)
				drawSprite(pState.Assets, texID, xPos, yPos, colorNone)
			}

			if isWater(texID) {
				animationOffset := bState.WaterAnimationFrame * 13
				drawSprite(pState.Assets, texID+animationOffset, xPos, yPos, colorNone)
			}

			// @todo: tutaj funkcja spędza większość czasu, może coś da się z tym zrobić?
			if isLandOrOther(texID) && !currentTile.isTree() && !isHealingShrine(texID) {
				drawSprite(pState.Assets, texID, xPos, yPos, colorNone)
			}

			switch texID {
			// B. Małe ognisko (stare 68 -> SPRITE_GADGET_14)
			case spriteGadget14:
				frame := (bState.FireAnimationFrame + uint16(xAxis+yAxis)) % 4

				drawSprite(pState.Assets, spriteGadget14, xPos, yPos, colorNone)
				drawSprite(pState.Assets, spriteFire08+frame, xPos, yPos, colorNone)

			// C. Duże ognisko (stare 69 -> SPRITE_GADGET_15)
			case spriteGadget15:
				frame := (bState.FireAnimationFrame + uint16(xAxis+yAxis)) % 4

				// @reminder: spriteGadget15 to punkt zwycięstwa - 29.12.2026
				drawSprite(pState.Assets, spriteGadget14, xPos, yPos, colorNone)
				drawSprite(pState.Assets, spriteFire04+frame, xPos, yPos, colorNone)

			// D. Punkt Zwycięstwa (stare 301)
			case spriteVictoryPoint:
				drawVictoryPoint(xPos, yPos, bState.FireAnimationFrame, pState)
			}
		}
	}
}

func drawBuilding(startY, endY uint8, bState *battleState, ps *programState) {
	// Przechodzimy bezpośrednio po liście budynków
	for _, bld := range bState.Buildings {
		if !bld.Exists || bld.Type == buildingPalisade {
			continue
		}

		// Sprawdzamy kafelki zajmowane przez budynek
		for _, currentTile := range bld.OccupiedTiles {
			// Rysujemy tylko te, które są w widocznym zasięgu kamery (oś Y)
			if currentTile.Y >= startY && currentTile.Y < endY {
				id := bState.Board.tiles[currentTile.X][currentTile.Y].textureID
				if isBuildingTerrain(id) {
					finalID := id
					if flagID, ok := flagAnimationMap[uint8(id)]; ok && (bState.FireAnimationFrame+uint16(currentTile.X)+uint16(currentTile.Y))%2 == 1 {
						finalID = uint16(flagID)
					}
					drawSprite(ps.Assets, finalID, float32(currentTile.X)*float32(tileWidth), float32(currentTile.Y)*float32(tileHeight), bld.Owner)
				}
			}
		}
	}
}

func drawPalisade(startX, startY, endX, endY uint8, bState *battleState, ps *programState) {
	for yAxis := startY; yAxis < endY; yAxis++ {
		for xAxis := startX; xAxis < endX; xAxis++ {
			textureID := bState.Board.tiles[xAxis][yAxis].textureID
			if isPalisade(textureID) {
				drawSprite(ps.Assets, textureID, float32(xAxis)*float32(tileWidth), float32(yAxis)*float32(tileHeight), colorNone)
			}
		}
	}
}

func drawDryEarth(startX, startY, endX, endY uint8, bState *battleState, ps *programState) {
	for y := startY; y < endY; y++ {
		for x := startX; x < endX; x++ {
			textureID := bState.Board.tiles[x][y].textureID
			if isDryEarth(textureID) {
				drawSprite(ps.Assets, textureID, float32(x)*float32(tileWidth), float32(y)*float32(tileHeight), colorNone)
			}
		}
	}
}

func drawBuildings(startX, startY, endX, endY uint8, bState *battleState, ps *programState) {
	drawBuilding(startY, endY, bState, ps)
	drawPalisade(startX, startY, endX, endY, bState, ps)
	drawDryEarth(startX, startY, endX, endY, bState, ps)
}

func drawCorpsesUnitsTrees(startX, startY, endX, endY uint8, bState *battleState, pState *programState) {
	knowledge := &bState.HumanPlayerState.knowledge

	for boardRow := startY; boardRow < endY; boardRow++ {
		drawCorpses(boardRow, startX, endX, bState, pState)
	}

	for boardRow := startY; boardRow < endY; boardRow++ {
		// Popiół
		yPos := float32(boardRow) * float32(tileHeight)

		for x := startX; x < endX; x++ {
			currentTile := &bState.Board.tiles[x][boardRow]
			xPos := float32(x) * float32(tileWidth)

			// Pożaru nie pamiętamy
			if currentTile.hasAsh && currentTile.ashIntensity > 0.01 &&
				knowledge.stateAt(point{X: x, Y: boardRow}) == visibilityVisible {
				alphaFactor := currentTile.ashIntensity
				tint := rl.Fade(rl.White, alphaFactor)

				drawSpriteEx(spriteAsh00, xPos, yPos, colorNone, tint, pState)
			}
		}

		drawUnits(boardRow, startX, endX, bState, pState)

		for x := startX; x < endX; x++ {
			currentTile := &bState.Board.tiles[x][boardRow]
			xPos := float32(x) * float32(tileWidth)

			// Płonące kafelki
			if currentTile.isBurning && knowledge.stateAt(point{X: x, Y: boardRow}) == visibilityVisible {
				frame := (bState.FireAnimationFrame + uint16(x+boardRow)) % 4
				drawSprite(pState.Assets, currentTile.burnOverlayID+frame, xPos, yPos, colorNone)

			}

			// Duchy i tak za chwilę odejdą więc mogą zostać
			if currentTile.ghostEffect {
				phase1 := float64(x)*31 + float64(boardRow)*17
				phase2 := float64(x)*43 + float64(boardRow)*59

				drawGhostlySprite(spriteMissileGhostAttack, xPos, yPos, phase1, phase2, bState.LogicTickCounter, pState)
			}
		}
		// Drzewa
		drawTrees(boardRow, startX, endX, bState, pState)
	}
}

func drawUnits(boardRow, startX, endX uint8, bState *battleState, pState *programState) {
	knowledge := &bState.HumanPlayerState.knowledge

	for _, currentUnit := range bState.Units {
		if currentUnit.Exists && currentUnit.Y == boardRow && currentUnit.X >= startX && currentUnit.X < endX {
			// Wrogie jednostki rysujemy jedynie jeżeli są w zasiegu wzroku.
			if currentUnit.Owner != bState.PlayerID &&
				knowledge.stateAt(point{X: currentUnit.X, Y: currentUnit.Y}) != visibilityVisible {
				continue
			}

			drawUnit(currentUnit, bState, pState)
		}
	}
}

// spriteID zwraca duszka zwłok odpowiedniego dla bieżącej fazy rozkładu.
// Wspólne dla rysowania (drawCorpses) i pamięci mgły wojny (rememberCorpses).
// @reminder: @todo: pewnie trzeba będzie to wrzucić do innego pliku. Teraz może zostać.
func (c *corpse) spriteID() uint16 {
	switch c.Phase {
	case corpsesPhase2:
		return spriteEffectskeleton00 + uint16(c.SkeletonType)
	case corpsesPhase1:
		return corpseSprites[c.UnitType].Decay
	default:
		return corpseSprites[c.UnitType].Fresh
	}
}

func drawCorpses(y, startX, endX uint8, bState *battleState, pState *programState) {
	knowledge := &bState.HumanPlayerState.knowledge

	for _, currentCorpse := range bState.CorpsesList {
		if currentCorpse.Y == y && currentCorpse.X >= startX && currentCorpse.X < endX {
			if knowledge.stateAt(point{X: currentCorpse.X, Y: currentCorpse.Y}) != visibilityVisible {
				continue
			}

			posX := float32(currentCorpse.X) * float32(tileWidth)
			posY := float32(currentCorpse.Y) * float32(tileHeight)

			if currentCorpse.Phase == corpsesPhase2 {
				tint := rl.Fade(rl.White, float32(currentCorpse.Alpha)/corpsesMaxAlpha)
				drawSpriteEx(currentCorpse.spriteID(), posX, posY, colorNone, tint, pState)
			} else {
				drawSprite(pState.Assets, currentCorpse.spriteID(), posX, posY, currentCorpse.Owner)
			}
		}
	}

	// Pełne informacje o stanie mamy tylko dla zwłok w zasięgu wzroku.
	// Dla zobaczonych kiedyś przechowujemy to co wtedy zastaliśmy
	// Jeśli nie widzieliśmy nigdy to nie ma czego pokazywać.

	for x := startX; x < endX; x++ {
		remembered := knowledge.seen[x][y].corpsesSprite
		if remembered == 0 {
			continue
		}

		if knowledge.stateAt(point{X: x, Y: y}) != visibilityFog {
			continue
		}

		drawSprite(pState.Assets, remembered, float32(x)*float32(tileWidth), float32(y)*float32(tileHeight),
			knowledge.seen[x][y].corpsesOwner)
	}
}

func drawTrees(boardRow, startX, endX uint8, bState *battleState, pState *programState) {
	knowledge := &bState.HumanPlayerState.knowledge

	for boardColumn := startX; boardColumn < endX; boardColumn++ {
		currentTile := &bState.Board.tiles[boardColumn][boardRow]

		// jeśli nie jest drzewem to pomijamy
		if currentTile.treeState == noTree {
			continue
		}

		// Upadku drzewa w mgle nie rysujemy: nie wiemy, bo nie patrzymy.
		if currentTile.treeState != treeStraight &&
			knowledge.stateAt(point{X: boardColumn, Y: boardRow}) != visibilityVisible {
			continue
		}

		switch currentTile.treeState {
		case noTree:
			continue
		case treeStraight:
			drawStandingTree(boardColumn, boardRow, currentTile, bState, pState)
		case treeLeaning:
			drawLeaningTree(boardColumn, boardRow, currentTile, pState)
		case treeFalling, treeImpact, treeFell:
			drawFallingOrFallenTree(boardColumn, boardRow, currentTile, pState)
		}
	}
}

func drawStandingTree(boardColumn, boardRow uint8, t *tile, bState *battleState, ps *programState) {
	drawX := float32(boardColumn) * float32(tileWidth)
	drawY := float32(boardRow) * float32(tileHeight)

	if !t.isBurnt {
		drawX -= treeOffsetX
	}

	// 1. Pień
	drawSprite(ps.Assets, t.textureID, drawX, drawY, colorNone)

	// 2. Korona
	if boardRow > 0 {
		crownY := float32(boardRow-1) * float32(tileHeight)

		var crownID uint16

		if t.isBurnt {
			crownID = t.textureID + burntTreeCrownTextureOffset
		} else {
			crownID = t.textureID + treeCrownTextureOffset
		}

		drawSprite(ps.Assets, crownID, drawX, crownY, colorNone)

		// 3. Uruchomienie ognia
		if t.isBurning &&
			bState.HumanPlayerState.knowledge.stateAt(point{X: boardColumn, Y: boardRow}) == visibilityVisible {
			frame := (bState.FireAnimationFrame + uint16(boardColumn+boardRow)) % 4
			drawSprite(ps.Assets, spriteFire00+frame, drawX+treeOffsetX, crownY, colorNone)
		}
	}
}

func drawLeaningTree(boardColumn, boardRow uint8, currentTile *tile, pState *programState) {
	drawX := float32(boardColumn) * float32(tileWidth)
	drawY := float32(boardRow) * float32(tileHeight)

	var baseStump uint16

	if currentTile.isBurnt {
		baseStump = spriteBurntLeaningTreeStump
	} else {
		baseStump = spriteDryLeaningTreeStump
	}

	drawSprite(pState.Assets, baseStump, drawX, drawY, colorNone)
	drawSprite(pState.Assets, baseStump+1, drawX, drawY, colorNone)
	drawSprite(pState.Assets, baseStump+2, drawX, drawY, colorNone)
}

func drawFallingOrFallenTree(boardColumn, boardRow uint8, t *tile, ps *programState) {
	drawX := float32(boardColumn) * float32(tileWidth)
	drawY := float32(boardRow) * float32(tileHeight)

	var stumpID uint16

	// Tutaj nie wykorzystujemy wszystkich stanów ponieważ interesują nas tylko
	// i wyłącznie upadające drzewa
	switch t.treeState {
	case treeFalling:
		if t.isBurnt {
			stumpID = spriteBurntFallingTreeStump
		} else {
			stumpID = spriteDryFallingStump
		}
	case treeImpact, treeFell:
		if t.isBurnt {
			stumpID = spriteBurntFallenTreeStump
		} else {
			stumpID = spriteDryFallenTreeStump
		}
	}

	drawSprite(ps.Assets, stumpID, drawX, drawY, colorNone)
	drawSprite(ps.Assets, stumpID+1, drawX, drawY, colorNone)
}

// @todo: porozbijać na podfunkcje! Inaczej nie rozprawię się z tym potworem.
func drawWorldAndUnits(bState *battleState, pState *programState) {
	cam := bState.GameCamera

	// @todo: Sprawdź, czy mam rację: world… to część planszy, którą widzimy
	worldLeft := cam.Target.X - (cam.Offset.X / cam.Zoom)
	worldTop := cam.Target.Y - (cam.Offset.Y / cam.Zoom)
	worldRight := worldLeft + (pState.GameViewWidth / cam.Zoom)
	worldBottom := worldTop + (pState.VirtualHeight / cam.Zoom)

	// @todo: Sprawdź, czy mam rację: start… to część planszy, którą widzimy przeliczona na kafelki
	startXInt := int(worldLeft/float32(tileWidth)) - 1
	startYInt := int(worldTop/float32(tileHeight)) - 1
	endXInt := int(worldRight/float32(tileWidth)) + 2
	endYInt := int(worldBottom/float32(tileHeight)) + 2

	// Zabezpieczenie przed wyjściem poza początek planszy
	if startXInt < 0 {
		startXInt = 0
	}

	if startYInt < 0 {
		startYInt = 0
	}

	// Zabezpieczenie przed wyjściem poza koniec planszy
	if endXInt > int(boardMaxX) {
		endXInt = int(boardMaxX)
	}

	if endYInt > int(boardMaxY) {
		endYInt = int(boardMaxY)
	}

	// Konwersja bezpiecznych zakresów na uint8 dla funkcji rysujących
	startX := uint8(startXInt)
	startY := uint8(startYInt)
	endX := uint8(endXInt)
	endY := uint8(endYInt)

	// Przebieg 1: „płaskie” rzeczy, jak trawa, woda, mosty, sucha ziemia
	drawSoil(startX, startY, endX, endY, bState, pState)
	// Przebieg 2: budynki, sucha ziemia, palisady
	drawBuildings(startX, startY, endX, endY, bState, pState)
	// Przebieg 3: zwłoki, jednostki, drzewa
	drawCorpsesUnitsTrees(startX, startY, endX, endY, bState, pState)

	// Przebieg 4: efekty oraz nakładki
	drawEffectsAndInterfaces(startX, startY, endX, endY, bState, pState)

	// @reminder: wydaje mi się, że pociski powinny być pod nakładkami.
	// inaczej będą przesłaniać pasek życia.
	drawProjectiles(bState, pState)

	drawFogOverlay(startX, startY, endX, endY, bState, pState)
	drawSelectionBox(bState)
}

func drawFogOverlay(startX, startY, endX, endY uint8, bState *battleState, pState *programState) {
	knowledge := &bState.HumanPlayerState.knowledge

	for yAxis := startY; yAxis < endY; yAxis++ {
		for xAxis := startX; xAxis < endX; xAxis++ {
			var tint rl.Color
			switch knowledge.stateAt(point{X: xAxis, Y: yAxis}) {
			case visibilityUnexplored:
				tint = rl.White
			case visibilityFog:
				tint = rl.Fade(rl.Black, 0.1)
			case visibilityVisible:
				continue
			default:
				panic("drawFogOverlay niemożliwy stan!")
			}

			drawX := float32(xAxis) * float32(tileWidth)
			drawY := float32(yAxis) * float32(tileHeight)

			drawSpriteEx(spriteShadow01, drawX, drawY, colorNone, tint, pState)
			drawSpriteEx(spriteShadow02, drawX, drawY, colorNone, tint, pState)
			drawSpriteEx(spriteShadow03, drawX, drawY, colorNone, tint, pState)
			drawSpriteEx(spriteShadow04, drawX, drawY, colorNone, tint, pState)
		}
	}
}

func drawUnit(u *unit, bState *battleState, pState *programState) {
	screenX := float32(u.X) * float32(tileWidth)
	screenY := float32(u.Y) * float32(tileHeight)

	if u.State == stateMoving {
		unitIndex := u.Type.getLegacyUnitIndex()
		delayIndex := u.Delay

		if delayIndex > maxPhaseDelay {
			delayIndex = 16
		}
		if delayIndex < minPhaseDelay {
			delayIndex = 0
		}

		rawShiftX := float32(spriteXOffsetByUnitTypeAndDelay[unitIndex][delayIndex])
		rawShiftY := float32(spriteYOffsetByUnitTypeAndDelay[unitIndex][delayIndex])

		if int(u.Direction.X) > 0 {
			screenX -= rawShiftX
		} else if int(u.Direction.X) < 0 {
			screenX += rawShiftX
		}

		if int(u.Direction.Y) > 0 {
			screenY -= rawShiftY
		} else if int(u.Direction.Y) < 0 {
			screenY += rawShiftY
		}
	}

	finalID := getSpriteID(u)

	drawSpriteEx(finalID, screenX, screenY, u.Owner, rl.White, pState)

	if len(u.Wounds) > 0 {
		drawUnitWounds(u, screenX, screenY, pState)
	}

	drawActiveMagicShield(u, screenX, screenY, bState, pState)
}

// Pobiera jawne ID duszka z tablicy spriteTable na podstawie stanu jednostki.
// Zastępuje matematyczne obliczenia ze starego układu.
func getSpriteID(u *unit) uint16 {
	anim := u.getAnimationType()
	dir := u.animationDirection()

	delayIdx := int(u.Delay)
	if delayIdx > int(maxPhaseDelay) {
		delayIdx = int(maxPhaseDelay)
	}
	if delayIdx < int(minPhaseDelay) {
		delayIdx = int(minPhaseDelay)
	}

	return spriteTable[u.Type][anim][dir][delayIdx]
}

const (
	animFramesCount = 4
	directionsCount = 9
	animTypesCount  = 3

	delayStatesCount = 17
)

// @todo: dodaj migotanie tarczy, gdy się kończy
func drawActiveMagicShield(u *unit, screenX, screenY float32, bState *battleState, ps *programState) {
	if u.Type == unitPriestess && u.hasMagicShield {
		// 0. Podkładka.
		centerX := int32(screenX) + int32(tileWidth/2)  //nolint:mnd
		centerY := int32(screenY) + int32(tileHeight/2) //nolint:mnd
		radius := float32(6.0)                          //nolint:mnd
		shieldGlow := rl.Fade(rl.Violet, 0.1)           //nolint:mnd

		rl.DrawCircle(centerX, centerY, radius, shieldGlow)

		// 1. Rysowanie właściwej tarczy.
		// @reminder: dzielę przez cztery, bo tyle klatek ma uruchomienie magicznej tarczy.
		frame := bState.FireAnimationFrame % 4 //nolint:mnd
		drawSprite(ps.Assets, spriteMagicShield00+frame, screenX, screenY, colorNone)
	}
}

// @todo: koniecznie wrócić do tej funkcji i ją przepisz, rozbij, bo jest dramat!
func drawUnitWounds(u *unit, screenX, screenY float32, ps *programState) {
	// Stałe offsety, aby krew była na środku kafelka 16x14.
	const centerOffsetX = 8.0

	const centerOffsetY = 7.0

	for _, currentWound := range u.Wounds {
		// Wybór tekstury
		effectID := spriteEffectHit00
		if currentWound.IsSevere && currentWound.Timer <= 10 {
			effectID = spriteEffectHit01
		}

		def := spriteRegistry[effectID]
		if def.cropWidth == 0 {
			continue
		}

		tex := ps.Assets.getAtlas(def.atlasID, colorNone)

		sourceRec := rl.NewRectangle(
			float32(def.cropX), float32(def.cropY),
			float32(def.cropWidth), float32(def.cropHeight),
		)

		// Skalowanie rany
		destW := float32(def.cropWidth) * currentWound.Scale
		destH := float32(def.cropHeight) * currentWound.Scale

		// Pozycja finalna: pozycja jednostki + środek kafelka + losowy offset rany
		destRect := rl.NewRectangle(
			screenX+centerOffsetX+currentWound.OffsetX,
			screenY+centerOffsetY+currentWound.OffsetY,
			destW,
			destH,
		)

		origin := rl.NewVector2(destW/2, destH/2)

		rl.DrawTexturePro(tex, sourceRec, destRect, origin, currentWound.Rotation, rl.White)
	}
}

//nolint:cyclop
func vectorToDirectionIndex(dx, dy int) uint16 {
	switch {
	case dx == 0 && dy == -1:
		return uint16(directionUp)
	case dx == 1 && dy == -1:
		return uint16(directionUpRight)

	case dx == 1 && dy == 0:
		return uint16(directionRight)

	case dx == 1 && dy == 1:
		return uint16(directionDownRight)

	case dx == 0 && dy == 1:
		return uint16(directionDown)

	case dx == -1 && dy == 1:
		return uint16(directionDownLeft)

	case dx == -1 && dy == 0:
		return uint16(directionLeft)

	case dx == -1 && dy == -1:
		return uint16(directionUpLeft)

	case dx == 0 && dy == 0:
		return uint16(directionNone)
	default:
		return uint16(directionNone)
	}
}

// drawSelectionBox odpowiada za rysowanie prostokąta do zaznaczania jednostek.
func drawSelectionBox(bState *battleState) {
	if !bState.DragContext.IsActive {
		return
	}

	// 1. Pobieramy obecną mysz i zamieniamy ją na WIRTUALNĄ (bo takiej używa logika gry)
	// Bez tego, na dużym monitorze kursor "ucieknie" od ramki.
	currentScreenMouse := bState.DragContext.CurrentPos

	// 2. Konwertujemy punkty z Wirtualnego Ekranu na Świat Gry
	worldMaxX := float32(boardMaxX) * float32(tileWidth)
	worldMaxY := float32(boardMaxY) * float32(tileHeight)

	// Start zaznaczania (zapamiętany w input.go jako wirtualny ekran) → Świat
	worldStart := rl.GetScreenToWorld2D(bState.DragContext.AnchorPos, bState.GameCamera)

	// Obecna mysz (wirtualny ekran) → Świat
	worldEnd := rl.GetScreenToWorld2D(currentScreenMouse, bState.GameCamera)

	if worldEnd.X < 0 {
		worldEnd.X = 0
	}
	if worldEnd.X > worldMaxX {
		worldEnd.X = worldMaxX
	}
	if worldEnd.Y < 0 {
		worldEnd.Y = 0
	}
	if worldEnd.Y > worldMaxY {
		worldEnd.Y = worldMaxY
	}

	// 3. Obliczamy wymiary w Świecie Gry
	x := float32(math.Min(float64(worldStart.X), float64(worldEnd.X)))
	y := float32(math.Min(float64(worldStart.Y), float64(worldEnd.Y)))
	width := float32(math.Abs(float64(worldEnd.X - worldStart.X)))
	height := float32(math.Abs(float64(worldEnd.Y - worldStart.Y)))

	rect := rl.NewRectangle(x, y, width, height)

	// Linia musi mieć grubość niezależną od przybliżenia, inaczej może stać się niewidoczna
	const minScreenThicknessPixels = 1.5

	requiredWorldThickness := minScreenThicknessPixels / bState.GameCamera.Zoom

	finalThickness := float32(math.Max(1.0, float64(requiredWorldThickness)))

	// Rysowanie
	rl.DrawRectangleLinesEx(rect, finalThickness, rl.White) // Zielona ramka, klasyk RTS
}

func drawEffectsAndInterfaces(startX, startY, endX, endY uint8, bState *battleState, pState *programState) {
	drawHealingShrines(bState, pState)
	drawTransformationShrines(bState, pState)
	drawBuildingsInterfaces(bState)
	drawUnitsInterfaces(startX, startY, endX, endY, bState)
}

func drawHealingShrines(bState *battleState, pState *programState) {
	// Kapliczka leczenia (stare 282/283)
	for _, shrine := range bState.HealingShrines {
		currentTile := &bState.Board.tiles[shrine.X][shrine.Y]
		xPos := float32(shrine.X) * float32(tileWidth)
		yPos := float32(shrine.Y) * float32(tileHeight)
		frame := (bState.FireAnimationFrame + uint16(shrine.X+shrine.Y)) % 2 //nolint:mnd
		animID := spriteEffectHeal00 + frame

		var tint rl.Color

		if currentTile.unit != nil && currentTile.unit.HP < currentTile.unit.MaxHP {
			tint = rl.White
		} else {
			tint = rl.Fade(rl.White, 0.7)
		}

		drawSpriteEx(animID, xPos, yPos, colorNone, tint, pState)
	}
}

func drawTransformationShrines(bState *battleState, pState *programState) {
	for _, shrine := range bState.TransformationPoints {
		currentTile := &bState.Board.tiles[shrine.X][shrine.Y]
		xPos := float32(shrine.X) * float32(tileWidth)
		yPos := float32(shrine.Y) * float32(tileHeight)
		frame := (bState.FireAnimationFrame + uint16(shrine.X+shrine.Y)) % 2 //nolint:mnd
		animID := spriteEffectHeal00 + frame

		var tint rl.Color

		if currentTile.unit.isAlive() && currentTile.unit.Type != unitBear {
			tint = rl.White
		} else {
			tint = rl.Fade(rl.White, 0.7)
		}

		drawSpriteEx(animID, xPos, yPos, colorNone, tint, pState)
	}
}

// === UI, MINIMAPA, KURSOR ===
// @reminder: muszę się zastanowić, czy nie przenieść tego poniżej do osobnego pliku, bo
// tutaj już jest strasznie zagracone.

func drawGameCursorOnRealScreen(bState *battleState, pState *programState, scale float32, iState inputState) {
	rl.HideCursor()

	realMousePos := rl.GetMousePosition()

	// 1. Wywołujemy otulinę, która zdecyduje jaki ID kursora zwrócić
	cursorID := getCursorIDFromContext(bState, pState, realMousePos, scale, iState)

	// 2. Animacja i rysowanie (to dzieje się niezależnie od tego, skąd wzięliśmy ID)
	cursorID = animateCursorID(cursorID, iState)
	drawCursorSprite(pState, cursorID, realMousePos, 3*bState.GameCamera.Zoom/scale)
}

func drawCursorSprite(pState *programState, cursorID uint16, pos rl.Vector2, scale float32) {
	def := spriteRegistry[cursorID]
	if def.cropWidth == 0 {
		return
	}

	var tex rl.Texture2D

	var srcRect rl.Rectangle

	if cursorID == spriteCursorFrameWhite {
		tex = pState.Assets.CursorWhiteFrame
		if tex.ID == 0 {
			return
		}

		srcRect = rl.NewRectangle(0, 0, float32(def.cropWidth), float32(def.cropHeight))
	} else {
		tex = pState.Assets.getAtlas(def.atlasID, colorNone)
		if tex.ID == 0 {
			return
		}

		srcRect = rl.NewRectangle(float32(def.cropX), float32(def.cropY), float32(def.cropWidth), float32(def.cropHeight))
	}

	finalX := pos.X + (float32(def.offX) * scale)
	finalY := pos.Y + (float32(def.offY) * scale)

	destW := float32(def.cropWidth) * scale
	destH := float32(def.cropHeight) * scale

	pState.RenderDestRect = rl.NewRectangle(finalX, finalY, destW, destH)
	pState.RenderOrigin = rl.NewVector2(0, 0)
	rl.DrawTexturePro(tex, srcRect, pState.RenderDestRect, pState.RenderOrigin, 0, rl.White)
}

// @todo: @reminder" muszę dodać zwrotkę pokazującą ile coś kosztuje mleka
func drawMilkBarVisualizer(bState *battleState, pState *programState) {
	anchorX := pState.GameViewWidth
	barX := anchorX + milkBarOffsetX
	barY := milkBarY
	barWidth := milkBarWidth
	barHeight := milkBarHeight

	currentMilk := float32(bState.HumanPlayerState.Milk)

	fillRatio := currentMilk / maxMilk

	if fillRatio > 1.0 {
		fillRatio = 1.0
	}

	filledHeight := barHeight * fillRatio
	fillY := barY + barHeight - filledHeight

	rl.DrawRectangle(int32(barX), int32(fillY), int32(barWidth), int32(filledHeight), rl.White)

	capacityLineRation := float32(bState.HumanPlayerState.MaxMilk) / maxMilk
	if capacityLineRation > 1.0 {
		capacityLineRation = 1.0
	}

	redLineY := barY + barHeight - (barHeight * capacityLineRation)

	rl.DrawLineEx(
		rl.NewVector2(barX, redLineY),
		rl.NewVector2(barX+barWidth, redLineY),
		2.0,
		rl.Red,
	)
}

func drawGameUI(bState *battleState, pState *programState) {
	anchorX := pState.GameViewWidth

	// 1. Rysowanie TŁA (Drewniany panel)
	if pState.Assets.WoodPanel.ID != 0 {
		pState.RenderDestRect = rl.NewRectangle(
			anchorX,
			0,
			float32(uiPanelVirtualWidth),
			float32(virtualScreenHeight),
		)
		// Źródło tekstury
		pState.RenderSrcRect = rl.NewRectangle(0, 0, float32(pState.Assets.WoodPanel.Width), float32(pState.Assets.WoodPanel.Height))

		rl.DrawTexturePro(pState.Assets.WoodPanel, pState.RenderSrcRect, pState.RenderDestRect, rl.NewVector2(0, 0), 0, rl.White)
	}

	// 2. Przyciski, pasek z mlekiem
	drawMilkBarVisualizer(bState, pState)
	drawButtons(bState, pState)

	// 3. Mapa
	minimapX := anchorX + minimapOffsetX
	minimapY := float32(0) + minimapOffsetY
	drawMinimapUnits(minimapX, minimapY, mapDisplayWidth, mapDisplayHeight, pState.GameViewWidth, bState, pState)
}

// @todo: funkcja łamie zasadę rozdzielenia Dane-Logika-Rysowanie!
func drawButtons(bState *battleState, ps *programState) {
	// Punkt zaczepienia panelu (prawa strona ekranu)
	anchorX := ps.GameViewWidth

	// Pętla po 5 slotach przycisków
	for actionIndex := range uiActionMaxButtons {
		// 1. Pobieramy dane z battleState
		action := bState.UI.CurrentActions[actionIndex]

		// Jak nieaktywny, to nie rysujemy i nie klikamy
		if !action.IsActive {
			continue
		}

		// 2. Obliczamy pozycję (Layout)
		buttonY := uiAnchorOffsetY + (float32(actionIndex) * (btnHeight + btnMarginY))
		buttonX := anchorX + uiAnchorOffsetX
		rect := rl.NewRectangle(buttonX, buttonY, btnWidth, btnHeight)

		// Zapisujemy prostokąt do battleState (dla input.go)
		bState.UI.ActionButtons[actionIndex] = rect

		// @reminder: chwilowo wyłączyłem, ale myślę, że rozjaśnienie ikonki przycisku nad którym
		// się znajduje mysz będzie przydatny, powinno się to też powiązać ze wskazaniem ile miar
		// mleka to będzie kosztować
		// 3. Obsługa myszy (podświetlenie)
		// mousePos := screenToVirtualCoords(ps, rl.GetMousePosition())
		// isHover := rl.CheckCollisionPointRec(mousePos, rect)
		// bgColor := rl.Pink
		//
		// if isHover {
		// 	bgColor = rl.LightGray
		// }
		//
		// // Rysujemy tło przycisku
		// rl.DrawRectangleRec(rect, bgColor)

		iconID := action.IconID

		def := spriteRegistry[iconID]
		// Pobieramy odpowiedni atlas z AssetManagera
		// Używamy bs.PlayerID, żeby jednostki miały kolor gracza

		tex := rl.Texture2D{}

		var iconScale float32

		switch {
		case action.Cmd.Spell == spellMagicShield:
			tex = ps.Assets.getAtlas(def.atlasID, colorNone)
			iconScale = 1
		case action.Cmd.Spell == spellMagicSight:
			tex = ps.Assets.getAtlas(def.atlasID, colorNone)
			iconScale = 1
		case action.Cmd.ActionType == cmdUStop:
			tex = ps.Assets.getAtlas(def.atlasID, colorNone)
			iconScale = 1
		case action.Cmd.ActionType == cmdBProduce:
			tex = ps.Assets.getAtlas(def.atlasID, bState.PlayerID)
			iconScale = 0.8
		case action.State == mouseStatePlaceConstruction:
			tex = ps.Assets.getAtlas(def.atlasID, colorNone)
			iconScale = 1
		case action.State == mouseStateWorking:
			tex = ps.Assets.getAtlas(def.atlasID, colorNone)
			iconScale = 1
		case action.State == mouseStateCasting:
			switch action.Cmd.Spell {
			case spellMagicShower:
				tex = ps.Assets.getAtlas(def.atlasID, colorNone)
				drawTripleIcon(tex, def, rect)

				continue
			default:
				panic("nieobsługiwany rodzaj czaru. drawingBattle.go drawingButtons się wykrzaczyło")
			}

		default:
			// 4. Napis (Label)
			fontSize := int32(10)
			textWidth := rl.MeasureText(action.Label, fontSize)
			textX := rect.X + (rect.Width/2 - float32(textWidth)/2)
			textY := rect.Y + rect.Height - 12 // Na dole przycisku
			rl.DrawText(action.Label, int32(textX), int32(textY), fontSize, rl.Black)
		}

		// Wyznaczamy wycinek z atlasu (Source)
		srcRect := rl.NewRectangle(float32(def.cropX), float32(def.cropY), float32(def.cropWidth), float32(def.cropHeight))
		if def.flipX {
			srcRect.Width = -srcRect.Width
		}
		// Centrujemy ikonę na przycisku
		// Skalujemy ją, żeby zajmowała np. 80% wysokości przycisku
		scale := (rect.Height * iconScale) / float32(def.cropHeight)
		destW := float32(def.cropWidth) * scale
		destH := float32(def.cropHeight) * scale
		destX := rect.X + (rect.Width-destW)/2
		destY := rect.Y + (rect.Height-destH)/2
		rl.DrawTexturePro(tex, srcRect, rl.NewRectangle(destX, destY, destW, destH), rl.Vector2{}, 0, rl.White)
	}
}

// @todo: będzie wykorzystane przy rysowaniu ikonek już z ostatecznego układu.
func drawTripleIcon(tex rl.Texture2D, def spriteDef, btnRect rl.Rectangle) {
	// 0. Źródło: Jaki duszek będzie wykorzystany do narysowania potrojonej ikonki.
	srcW := float32(def.cropWidth)

	if def.flipX {
		srcW = -srcW
	}

	sourceRect := rl.NewRectangle(float32(def.cropX), float32(def.cropY), srcW, float32(def.cropHeight))
	textureOrigin := rl.NewVector2(0, 0)

	// 1. Wymiary: 85% wysokości przycisku.
	destH := btnRect.Height * tripleIconScale
	destW := destH * tileAspectRatio // Zachowanie proporcji

	// 2. Składanie.
	// Przesunięcie 35% szerokości.
	iconOffsetX := destW * tripleIconOverlapFactor

	// 3. Środkowanie potrojonego duszka.
	totalGroupWidth := destW + (2 * iconOffsetX)
	groupStartX := btnRect.X + (btnRect.Width-totalGroupWidth)/2.0

	// 4. Pozycjonowanie góra-dół.
	paddingY := btnRect.Height - destH

	// Skrajne przy górze, środkowa niżej.
	// aby uzyskać coś na podobieństwo '.'
	yHigh := btnRect.Y
	yLow := btnRect.Y + paddingY

	// 5. Rysowanie.
	// '__
	rl.DrawTexturePro(tex, sourceRect,
		rl.NewRectangle(groupStartX, yHigh, destW, destH),
		textureOrigin, 0, rl.White)

	// _._
	rl.DrawTexturePro(tex, sourceRect,
		rl.NewRectangle(groupStartX+iconOffsetX, yLow, destW, destH),
		textureOrigin, 0, rl.White)

	// __'
	rl.DrawTexturePro(tex, sourceRect,
		rl.NewRectangle(groupStartX+(2*iconOffsetX), yHigh, destW, destH),
		textureOrigin, 0, rl.White)
}

// drawVictoryPoint odpowiada jedynie za rysowanie miejsca ucieczki.
// @reminder: Zakłada istnienie osobnego atlasu dla nich.
func drawVictoryPoint(x, y float32, frame uint16, ps *programState) {
	tex := ps.Assets.VictoryPoint[frame%5]
	if tex.ID == 0 {
		return
	}

	def := spriteRegistry[spriteVictoryPoint]

	rl.DrawTextureRec(
		tex,
		rl.NewRectangle(0, 0, float32(def.cropWidth), float32(def.cropHeight)),
		rl.NewVector2(x+float32(def.offX), y+float32(def.offY)),
		rl.White,
	)
}
