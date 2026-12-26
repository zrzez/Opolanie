package main

// cursor.go

import rl "github.com/gen2brain/raylib-go/raylib"

// getCursorIDFromContext - otulina
// Sprawdza stan gry. Jeśli gameScreen → deleguje do determineCursorState.
// Jeśli inny stan → zwraca domyślny kursor.
func getCursorIDFromContext(bState *battleState, pState *programState, realMousePos rl.Vector2, scale float32, iState inputState) uint16 {
	if pState.CurrentState == gameScreen {
		virtualMouseX := realMousePos.X / scale
		virtualMouseY := realMousePos.Y / scale
		virtualMousePos := rl.NewVector2(virtualMouseX, virtualMouseY)

		return determineCursorState(bState, virtualMousePos, pState.GameViewWidth, pState.VirtualWidth, pState.VirtualHeight, iState)
	}

	return spriteCursorPointer
}

func determineCursorState(bState *battleState, mousePos rl.Vector2, viewW, totalW, viewH float32, iState inputState) uint16 {
	// 1. Czy poza planszą
	if screenCursor := checkScreenCursor(mousePos, viewW, totalW, viewH); screenCursor != 0 {
		return screenCursor
	}

	// 2. Na planszy
	// Musimy przeliczyć pozycję myszy na świat gry używając kamery
	worldMousePos := rl.GetScreenToWorld2D(mousePos, bState.GameCamera)
	tileX := uint8(worldMousePos.X / float32(tileWidth))
	tileY := uint8(worldMousePos.Y / float32(tileHeight))

	if tileX >= boardMaxX || tileY >= boardMaxY {
		return spriteCursorStop
	}

	tileUnderCursor := &bState.Board.tiles[tileX][tileY]
	targetOwner := -1

	var targetedBuilding *building // Potrzebujemy wiedzieć, czy to budynek

	if tileUnderCursor.unit.isAlive() {
		targetOwner = int(tileUnderCursor.unit.Owner)
	} else if tileUnderCursor.building.isAlive() {
		targetOwner = int(tileUnderCursor.building.Owner)
		targetedBuilding = tileUnderCursor.building
	}

	hasSelection := bState.CurrentSelection.selection.Kind == targetUnit && bState.CurrentSelection.ownerID == bState.PlayerID

	// @todo: przemyśl nazwy poniższych funkcji, bo są bardzo mylące.
	if hasSelection {
		return cursorForSelection(bState, tileUnderCursor, targetOwner, targetedBuilding, iState)
	}

	return cursorForNoSelection(targetOwner, bState.PlayerID)
}

// Zwraca zero dla kursora na planszy lub odpowiedni duszek w pozostałych przypadkach.
func checkScreenCursor(mousePos rl.Vector2, viewW, totalW, viewH float32) uint16 {
	// Sprawdzamy przewijanie
	if mousePos.X > totalW-scrollZoneXThreshold {
		return spriteCursorArrowRight
	}

	if mousePos.X < scrollZoneXThreshold {
		return spriteCursorArrowLeft
	}

	if mousePos.Y < scrollZoneYThreshold {
		return spriteCursorArrowUp
	}

	if mousePos.Y > viewH-scrollZoneYThreshold {
		return spriteCursorArrowDown
	}

	// Sprawdzamy, czy mysz jest nad UI
	if mousePos.X >= viewW {
		return spriteCursorDefaultBig
	}

	// kursor jest nad planszą więc zwracam zero
	return 0
}

func cursorForSelection(bState *battleState, tileUnderCursor *tile, targetOwner int, targetBuilding *building, iState inputState) uint16 {
	if bState.MouseState == mouseStateWorking {
		if isValidWorkTarget(targetBuilding, bState.PlayerID) && !iState.IsCtrlKeyDown {
			return spriteBtnRepair
		}
		return spriteCursorStop
	}
	if bState.MouseState == mouseStateCasting {
		return spriteCursorCrossRed
	}

	selectedUnits := bState.getSelectedUnits()
	if len(selectedUnits) == 0 {
		return spriteCursorStop
	}

	anyMove, anyWork, anyAttack := false, false, false
	for _, u := range selectedUnits {
		cmdType, ok := resolveUnitRightClickCommand(u, tileUnderCursor, bState, iState)
		if !ok {
			continue
		}

		switch cmdType {
		case cmdUAttack, cmdUStealCow:
			anyAttack = true
		case cmdUBuild, cmdURepair:
			anyWork = true
		case cmdUMove:
			anyMove = true
		}
	}

	switch {
	case anyAttack:
		return spriteCursorCrossRed
	case anyWork:
		return spriteBtnRepair
	case anyMove:
		return spriteCursorCrossWhite
	}
	return spriteCursorStop
}

func cursorForNoSelection(targetOwner int, playerID PlayerID) uint16 {
	// Wróg
	if targetOwner != -1 && targetOwner != int(playerID) {
		return spriteCursorFrameRed
	}

	// Swój
	if targetOwner == int(playerID) {
		return spriteCursorFrameWhite
	}

	// Pusto
	return spriteCursorDefaultBig
}

func animateCursorID(cursorID uint16, iState inputState) uint16 {
	const cursorAnimSpeed = 4.0
	animPhase := int(rl.GetTime()*cursorAnimSpeed) % 2

	if cursorID == spriteCursorCrossWhite {
		if iState.IsRightMouseButtonDown {
			return spriteCursorSmallWhite
		}

		if animPhase == 1 {
			return spriteCursorCrossMedWhite
		}
	}

	if cursorID == spriteCursorCrossRed {
		if iState.IsRightMouseButtonDown {
			return spriteCursorCrossMedRed
		}

		if animPhase == 1 {
			return spriteCursorCrossMedRed
		}
	}

	return cursorID
}
