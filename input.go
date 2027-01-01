package main

// input.go

import (
	"fmt"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// OBSŁUGA WEJŚCIA - UI I INTERFEJS

func pollInput(pState *programState) inputState {
	screenMouse := rl.GetMousePosition()
	virtualMouse := screenToVirtualCoords(pState, screenMouse)

	iState := inputState{
		MousePosition:              virtualMouse,
		IsLeftMouseButtonDown:      rl.IsMouseButtonDown(rl.MouseButtonLeft),
		IsLeftMouseButtonPressed:   rl.IsMouseButtonPressed(rl.MouseButtonLeft),
		IsLeftMouseButtonReleased:  rl.IsMouseButtonReleased(rl.MouseButtonLeft),
		IsRightMouseButtonDown:     rl.IsMouseButtonDown(rl.MouseButtonRight),
		IsRightMouseButtonPressed:  rl.IsMouseButtonPressed(rl.MouseButtonRight),
		IsRightMouseButtonReleased: rl.IsMouseButtonReleased(rl.MouseButtonRight),
		IsCtrlKeyDown:              rl.IsKeyDown(rl.KeyLeftControl) || rl.IsKeyDown(rl.KeyRightControl),
		IsShiftKeyDown:             rl.IsKeyDown(rl.KeyLeftShift) || rl.IsKeyDown(rl.KeyRightShift),
		IsMinusKeyPressed:          rl.IsKeyPressed(rl.KeyKpSubtract) || rl.IsKeyPressed(rl.KeyMinus),
		IsPlusOrEqualKeyPressed:    rl.IsKeyPressed(rl.KeyKpAdd) || rl.IsKeyPressed(rl.KeyEqual),
		IsStopKeyPressed:           rl.IsKeyPressed(rl.KeyS),
		IsCastKeyPressed:           rl.IsKeyPressed(rl.KeyC),
		IsArrowLeftKeyDown:         rl.IsKeyDown(rl.KeyLeft),
		IsArrowRightKeyDown:        rl.IsKeyDown(rl.KeyRight),
		IsArrowUpKeyDown:           rl.IsKeyDown(rl.KeyUp),
		IsArrowDownKeyDown:         rl.IsKeyDown(rl.KeyDown),
		MouseWheelMove:             rl.GetMouseWheelMove(),
	}

	for i := range iState.NumberKeyPressed {
		iState.NumberKeyPressed[i] = rl.IsKeyPressed(rl.KeyZero + int32(i))
	}

	return iState
}

// pozwala na poprawne konsumowanie naciskanych przycisków. Bez tego sygnał może być
// wielokrotnie użyty, np. jedno naciśnięcie myszą dać 2x wyprodukuj drwala.
func mergePendingEdges(iState, pending inputState) inputState {
	iState.IsLeftMouseButtonPressed = iState.IsLeftMouseButtonPressed || pending.IsLeftMouseButtonPressed
	iState.IsLeftMouseButtonReleased = iState.IsLeftMouseButtonReleased || pending.IsLeftMouseButtonReleased
	iState.IsRightMouseButtonPressed = iState.IsRightMouseButtonPressed || pending.IsRightMouseButtonPressed
	iState.IsRightMouseButtonReleased = iState.IsRightMouseButtonReleased || pending.IsRightMouseButtonReleased
	iState.IsMinusKeyPressed = iState.IsMinusKeyPressed || pending.IsMinusKeyPressed
	iState.IsPlusOrEqualKeyPressed = iState.IsPlusOrEqualKeyPressed || pending.IsPlusOrEqualKeyPressed
	iState.IsStopKeyPressed = iState.IsStopKeyPressed || pending.IsStopKeyPressed
	iState.IsCastKeyPressed = iState.IsCastKeyPressed || pending.IsCastKeyPressed

	for i := range iState.NumberKeyPressed {
		iState.NumberKeyPressed[i] = iState.NumberKeyPressed[i] || pending.NumberKeyPressed[i]
	}

	iState.MouseWheelMove += pending.MouseWheelMove

	return iState
}

func clearEdges(iState inputState) inputState {
	iState.IsLeftMouseButtonPressed = false
	iState.IsLeftMouseButtonReleased = false
	iState.IsRightMouseButtonPressed = false
	iState.IsRightMouseButtonReleased = false
	iState.IsMinusKeyPressed = false
	iState.IsPlusOrEqualKeyPressed = false
	iState.IsStopKeyPressed = false
	iState.IsCastKeyPressed = false
	iState.NumberKeyPressed = [10]bool{}
	iState.MouseWheelMove = 0

	return iState
}

func handleGameUIClicks(iState inputState, bState *battleState, pState *programState) bool {
	virtualMouse := iState.MousePosition

	if handleMinimapInteraction(iState, bState, pState) {
		return true
	}

	if iState.IsLeftMouseButtonPressed {
		for btnIndex := range uiActionMaxButtons {
			action := bState.UI.CurrentActions[btnIndex]
			if !action.IsActive {
				continue
			}
			rect := bState.UI.ActionButtons[btnIndex]
			if rl.CheckCollisionPointRec(virtualMouse, rect) {
				cmdCopy := action.Cmd
				if action.State == mouseStateNormal {
					bState.HumanPlayerState.setCommand(&cmdCopy, bState)
				} else {
					bState.PendingCommand = &cmdCopy
					bState.MouseState = action.State

					switch action.State {
					case mouseStatePlaceConstruction:
						bState.CurrentMessage.text = "Wskaż miejsce"
						bState.CurrentMessage.duration = 60
					case mouseStateWorking:
						bState.CurrentMessage.text = "Wskaż budynek do naprawy"
						bState.CurrentMessage.duration = 60
					case mouseStateCasting:
						bState.CurrentMessage.text = "Wskaż cel czaru"
						bState.CurrentMessage.duration = 60
					default:
						bState.MouseState = mouseStateNormal
					}
				}
				return true
			}
		}
		return true
	}
	return false
}

func handleGameShortcuts(bState *battleState, iState inputState) bool {

	// spowolnienie gry
	if iState.IsMinusKeyPressed {
		if bState.GameSpeed > 0 {
			bState.GameSpeed--

			return true
		}
	}

	// przyspieszenie gry
	if iState.IsPlusOrEqualKeyPressed {
		if bState.GameSpeed < maxGameSpeedLevel {
			bState.GameSpeed++

			return true
		}
	}

	for i := range iState.NumberKeyPressed {
		if iState.NumberKeyPressed[i] {
			if iState.IsShiftKeyDown {
				if bState.CurrentSelection.ownerID != bState.PlayerID {
					return true
				}

				var selectedUnitIDs []unitID

				for _, currentUnit := range bState.Units {
					if currentUnit.Exists && currentUnit.Owner == bState.PlayerID && currentUnit.IsSelected {
						selectedUnitIDs = append(selectedUnitIDs, currentUnit.ID)
					}
				}

				bState.ControlGroups[i] = controlGroup{}

				for _, uID := range selectedUnitIDs {
					bState.ControlGroups[i].units = append(bState.ControlGroups[i].units, controlGroupUnit{unitID: uID})
				}

				return true
			}

			if len(bState.ControlGroups[i].units) == 0 {
				return true
			}

			clearSelection(bState)

			firstUnitInGroup := true
			for _, groupUnit := range bState.ControlGroups[i].units {
				currentUnit, ok := bState.getUnitByID(groupUnit.unitID)
				if ok && currentUnit.Exists && currentUnit.Owner == bState.PlayerID {
					currentUnit.IsSelected = true
					if firstUnitInGroup {
						bState.CurrentSelection = selectionState{
							ownerID: currentUnit.Owner,
							selection: targetReference{
								Kind: targetUnit,
								ID:   uint(currentUnit.ID),
							},
						}
						firstUnitInGroup = false
					}
				}
			}
			if firstUnitInGroup {
				clearSelection(bState)
			}
			bState.MouseState = mouseStateNormal

			return true
		}
	}

	if bState.CurrentSelection.selection.Kind == targetUnit && bState.CurrentSelection.ownerID == bState.PlayerID {
		selectedUnit, ok := bState.getUnitByID(unitID(bState.CurrentSelection.selection.ID))
		if !ok || !selectedUnit.Exists {
			clearSelection(bState)
			return false
		}

		if iState.IsStopKeyPressed {
			selectedUnit.addUnitCommand(bState.PendingCommand, bState)
			return true
		}
		if iState.IsCastKeyPressed {
			if selectedUnit.Type.isCaster() && selectedUnit.Mana >= spellBufferMagicShower {
				bState.MouseState = mouseStateCasting
				return true
			}
		}
	}

	return false
}

// handleCameraScroll obsługuje przewijanie kamery.
func handleCameraScroll(iState inputState, bState *battleState, pState *programState) bool {
	scrollSpeed := 200.0 * rl.GetFrameTime()
	moved := false

	// --- ZMIANA: Obsługa przybliżania skokowego (Integer/Step Scaling) ---
	wheelMove := iState.MouseWheelMove
	if wheelMove != 0 {
		// Krok 0.5 jest bezpieczny dla kafelków 16x14 (bo 16*1.5=24, 14*1.5=21 - liczby całkowite)
		const zoomStep = 0.5

		currentZoom := bState.GameCamera.Zoom
		newZoom := currentZoom

		if wheelMove > 0 {
			// Przybliżanie: Znajdź następny "poziom" w górę
			// math.Floor zapewnia, że jak masz np. 1.1, to "zresetuje" do bazy i skoczy do 1.5
			newZoom = float32(math.Floor(float64(currentZoom/zoomStep))+1) * zoomStep
		} else {
			// Oddalanie: Znajdź poprzedni "poziom" w dół
			newZoom = float32(math.Ceil(float64(currentZoom/zoomStep))-1) * zoomStep
		}

		// Bezpieczniki (Clamp)
		if newZoom < 0.5 {
			newZoom = 0.5
		}
		if newZoom > 4.0 { // Możesz dać 3.0 lub 4.0, zależy jak bardzo chcesz zbliżyć
			newZoom = 4.0
		}

		// Przypisujemy tylko jeśli wartość faktycznie się zmieniła
		if newZoom != currentZoom {
			bState.GameCamera.Zoom = newZoom
			moved = true
		}
	}

	// --- 1. Obsługa Klawiatury ---
	if iState.IsArrowRightKeyDown {
		bState.GameCamera.Target.X += scrollSpeed
		moved = true
	}

	if iState.IsArrowLeftKeyDown {
		bState.GameCamera.Target.X -= scrollSpeed
		moved = true
	}
	if iState.IsArrowUpKeyDown {
		bState.GameCamera.Target.Y -= scrollSpeed
		moved = true
	}
	if iState.IsArrowDownKeyDown {
		bState.GameCamera.Target.Y += scrollSpeed
		moved = true
	}

	// --- 2. Obsługa Myszki (Krawędzie Ekranu) ---
	if iState.MousePosition.X < scrollZoneXThreshold && iState.MousePosition.X >= 0 {
		bState.GameCamera.Target.X -= scrollSpeed
		moved = true
	}
	if iState.MousePosition.X > pState.VirtualWidth-scrollZoneXThreshold {
		bState.GameCamera.Target.X += scrollSpeed
		moved = true
	}
	if iState.MousePosition.Y < scrollZoneYThreshold {
		bState.GameCamera.Target.Y -= scrollSpeed
		moved = true
	}
	if iState.MousePosition.Y > pState.VirtualHeight-scrollZoneYThreshold {
		bState.GameCamera.Target.Y += scrollSpeed
		moved = true
	}

	// --- 3. Ograniczenie Kamery (Clamping) ---
	fullMapWidth := float32(uint16(boardMaxX) * uint16(tileWidth))
	fullMapHeight := float32(uint16(boardMaxY) * uint16(tileHeight))

	clampCameraTarget(&bState.GameCamera, fullMapWidth, fullMapHeight, pState.GameViewWidth, pState.VirtualHeight)

	return moved
}

func handleBoardInitialChecks(iState inputState, bState *battleState, pState *programState) (bool, uint8, uint8) {
	// Sprawdzamy dynamiczną szerokość widoku
	if iState.MousePosition.X < 0 || iState.MousePosition.X >= pState.GameViewWidth {
		return true, 0, 0
	}

	worldPos := rl.GetScreenToWorld2D(iState.MousePosition, bState.GameCamera)
	tileX := uint8(worldPos.X / float32(tileWidth))
	tileY := uint8(worldPos.Y / float32(tileHeight))

	if tileX >= boardMaxX || tileY >= boardMaxY {
		if iState.IsLeftMouseButtonPressed && !bState.DragContext.IsActive {
			clearSelection(bState)
		}

		return true, tileX, tileY
	}

	return false, tileX, tileY
}

func handleBoardRightClick(iState inputState, bState *battleState, tileX, tileY uint8) (clickHandled bool) {
	if !iState.IsRightMouseButtonPressed {
		return false
	}

	if bState.MouseState > mouseStateNormal {
		bState.MouseState = mouseStateNormal
		bState.PendingCommand = nil
		bState.DragContext.IsActive = false
		bState.CurrentMessage.text = "Anulowano"
		bState.CurrentMessage.duration = 30
		return true
	}

	selectedUnits := bState.getSelectedUnits()

	if len(selectedUnits) == 0 {
		return false
	}

	targetedTile := &bState.Board.tiles[tileX][tileY]
	tileAsPoint := point{X: tileX, Y: tileY}
	humanK := bState.HumanPlayerState.knowledge
	visible := humanK.stateAt(tileAsPoint) == visibilityVisible

	liveUnit := targetedTile.unit
	liveBuilding := targetedTile.building
	rememberedType, rememberedOwner := humanK.knownBuildingAt(tileAsPoint)
	rememberedEnemyBuilding := rememberedType != buildingNone && rememberedOwner != bState.PlayerID

	targetRef := targetReference{Position: tileAsPoint, Kind: targetTile}
	rememberedBuildingGone := false

	switch {
	case liveUnit.isAlive() && (liveUnit.Owner == bState.PlayerID || visible):
		targetRef.Kind, targetRef.ID = targetUnit, uint(liveUnit.ID)

	case liveBuilding.isAlive() && (liveBuilding.Owner == bState.PlayerID || visible):
		targetRef.Kind, targetRef.ID = targetBuilding, uint(liveBuilding.ID)

	case rememberedEnemyBuilding && liveBuilding.isAlive():
		targetRef.Kind, targetRef.ID = targetBuilding, uint(liveBuilding.ID)

	case rememberedEnemyBuilding:
		// Zburzony, zanim doszliśmy: łagodna porażka, ruch w to miejsce zamiast ataku widma.
		rememberedBuildingGone = true
		// bState.CurrentMessage.text = "Cel zniknął"
		// bState.CurrentMessage.duration = 60
	}

	anyCommandValid := false

	for _, u := range selectedUnits {
		cmdType, isCommandValid := resolveUnitRightClickCommand(u, targetedTile, bState, iState)
		if rememberedBuildingGone {
			cmdType = cmdUMove
			isCommandValid = true // ruch na oślep, nie zdradzamy przechodniości odrzuceniem
		}

		if !isCommandValid {
			continue
		}
		anyCommandValid = true
		cmd := command{
			ActionType:   cmdType,
			ExecutorID:   objectID(u.ID),
			Target:       targetRef,
			FriendlyFire: iState.IsCtrlKeyDown,
		}
		bState.HumanPlayerState.setCommand(&cmd, bState)
	}

	if !anyCommandValid {
		switch {
		case humanK.stateAt(tileAsPoint) == visibilityUnexplored:
			bState.CurrentMessage.text = "Nieznany teren!"
			bState.CurrentMessage.duration = 60
		case visible && targetedTile.isStandingTree():
			bState.CurrentMessage.text = "Zaznaczone jednostki nie mogą atakować drzew!"
			bState.CurrentMessage.duration = 60
		case visible && !targetedTile.isWalkable && !liveUnit.isAlive() && !liveBuilding.isAlive():
			bState.CurrentMessage.text = "Nieprzechodnie!"
			bState.CurrentMessage.duration = 60
		}
	}

	return true
}

func resolveUnitRightClickCommand(u *unit, targetTile *tile, bState *battleState, iState inputState,
) (cmdType commandType, isCommandValid bool) {

	visibility := bState.HumanPlayerState.knowledge.stateAt(point{X: targetTile.x, Y: targetTile.y})

	if visibility == visibilityVisible {
		return resolveRightClickOnSeenTile(u, targetTile, bState, iState)
	}

	return resolveRightClickOnUnseenTile(u, targetTile, bState, iState)
}

func resolveRightClickOnUnseenTile(u *unit, targetTile *tile, bState *battleState, iState inputState,
) (cmdType commandType, isCommandValid bool) {

	tileAsPoint := point{X: targetTile.x, Y: targetTile.y}
	humanK := bState.HumanPlayerState.knowledge

	// Własna jednostka ??
	if targetTile.unit.isAlive() && targetTile.unit.Owner == bState.PlayerID {
		return cmdUIdle, false
	}

	// Własny budynek zawsze znany
	if targetTile.building.isAlive() && targetTile.building.Owner == bState.PlayerID {
		switch {
		case iState.IsCtrlKeyDown || u.Type != unitAxeman:
			return cmdUIdle, false
		case targetTile.building.IsUnderConstruction:
			return cmdUBuild, true
		case targetTile.building.HP < targetTile.building.MaxHP:
			return cmdURepair, true
		}
		return cmdUIdle, false
	}

	// Nieznany kafelki: odrzucamy rozkazy celowane
	if humanK.stateAt(tileAsPoint) == visibilityUnexplored {
		return cmdUIdle, false
	}

	bldType, bldOwner := humanK.knownBuildingAt(tileAsPoint)
	if bldType == buildingNone || bldOwner == bState.PlayerID {
		// Ruch w mgłę na ślepo: teren zapamiętany, o przeszkodzie rozstrzyga odnajdywacz drogi
		return cmdUMove, true
	}

	// Reguły canAttackBuilding po rodzaju z pamięci
	canAttack := u.Type != unitMage && !u.Type.isHarmless() &&
		bldType != buildingBridge &&
		(bldType != buildingPalisade || u.Type.canDamagePalisades())
	if canAttack {
		return cmdUAttack, true
	}

	return cmdUIdle, false
}

func resolveRightClickOnSeenTile(u *unit, targetTile *tile, bState *battleState, iState inputState,
) (cmdType commandType, isCommandValid bool) {

	target := targetTile.combatTarget()
	_, targetOwner := targetTile.getTargetFromTile()
	hasObject := target.unit != nil || target.building != nil

	switch {
	// 0. Wyrwa w palisadzie: kafelek przechodni
	case target.building != nil && target.building.Type == buildingPalisade && target.building.IsUnderConstruction:
		return cmdUMove, true

	// 1. Pastuch kradnie wrogą krowę.
	case u.Type == unitShepherd && target.unit != nil &&
		target.unit.Type == unitCow && target.unit.Owner != bState.PlayerID:
		return cmdUStealCow, true

	// 2. Drwal: budowa/naprawa. Przed przypadkiem atakowania, bo most jest colorNone.
	case !iState.IsCtrlKeyDown && u.Type == unitAxeman && target.building != nil &&
		(targetOwner == bState.PlayerID || target.building.Type == buildingBridge):
		switch {
		case target.building.IsUnderConstruction:
			return cmdUBuild, true
		case target.building.HP < target.building.MaxHP:
			return cmdURepair, true
		}
		return cmdUIdle, false

	// 3. Atak: obcy obiekt, swój bratobójczo albo drzewo. Stojące drzewo jest nieprzechodnie,
	//    więc nigdy nie dzieli kafelka z obiektem
	case (hasObject && (targetOwner != bState.PlayerID || iState.IsCtrlKeyDown)) || targetTile.isStandingTree():
		if u.canAttack(&target) {
			return cmdUAttack, true
		}
		return cmdUIdle, false

	// 4. Obiekt, którego ta jednostka nie może ruszyć albo puste pole nieprzechodnie.
	case hasObject || !targetTile.isWalkable:
		return cmdUIdle, false
	}

	return cmdUMove, true
}

const dragThresholdPixels float32 = 3.0

func handleMouseStatePlacingConstruction(tileX, tileY uint8, bState *battleState) {
	cmd := bState.PendingCommand

	if cmd == nil {
		return
	}

	// Budowa wymaga bieżącej wiedzy o planszy: podwaliny muszą być w pełni widoczne.
	stats := buildingDefs[buildingType(cmd.CreateType)]
	humanK := bState.HumanPlayerState.knowledge
	for diffY := range stats.Height {
		for diffX := range stats.Width {
			centerX, centerY := tileX+diffX, tileY+diffY

			if centerX >= boardMaxX || centerY >= boardMaxY {
				continue // poza planszą będzie rozsądzane przez sprawdzenie w innym miejscu
			}

			switch humanK.stateAt(point{X: centerX, Y: centerY}) {
			case visibilityUnexplored:
				bState.CurrentMessage.text = "Nieznany teren!"
				bState.CurrentMessage.duration = 60

				return

			case visibilityFog:
				bState.CurrentMessage.text = "Miejsce musi być widoczne!"
				bState.CurrentMessage.duration = 60

				return
			}
		}
	}

	// Uzupełniamy rozkaz danymi z planszy wskazanymi przez kursor
	cmd.Target.Position.X, cmd.Target.Position.Y = tileX, tileY

	// Przekazujemy do węzła
	bState.HumanPlayerState.setCommand(cmd, bState) // @todo: czemu do cholery to potrzebuje bState jako argumentu?!
}

func handleMouseStateWorking(tileX, tileY uint8, bState *battleState, iState inputState) {
	cmd := bState.PendingCommand
	if cmd == nil {
		return
	}

	targetedBuilding := bState.Board.tiles[tileX][tileY].building
	// W ciemno nie zdradzamy obcego budynku: praca na własnym albo widzianym.
	if targetedBuilding != nil && targetedBuilding.Owner != bState.PlayerID &&
		bState.HumanPlayerState.knowledge.stateAt(point{X: tileX, Y: tileY}) != visibilityVisible {
		targetedBuilding = nil
	}

	if targetedBuilding == nil {
		bState.CurrentMessage.text = "Wskaż budynek! "
		bState.CurrentMessage.duration = 30
		return
	}

	switch {
	case targetedBuilding.IsUnderConstruction:
		cmd.ActionType = cmdUBuild
	case targetedBuilding.isRepairable(bState.PlayerID):
		cmd.ActionType = cmdURepair
	default:
		bState.CurrentMessage.text = "Budynek nie wymaga naprawy! "
		bState.CurrentMessage.duration = 60
		bState.PendingCommand = nil
		bState.MouseState = mouseStateNormal
		return
	}

	cmd.Target = targetReference{
		Kind:     targetBuilding,
		ID:       uint(targetedBuilding.ID),
		Position: point{X: tileX, Y: tileY},
	}

	cmd.FriendlyFire = iState.IsCtrlKeyDown

	// Budowa i naprawa dotyczy wyłącznie drwali. Wysyłamy tylko do nich,
	// Inaczej inne jednostki zgłąszałyby nieprawdziwe trudności.
	anyRecipient := false

	for _, u := range bState.getSelectedUnits() {
		if u.Type != unitAxeman {
			continue
		}

		anyRecipient = true
		unitCmd := *cmd
		unitCmd.ExecutorID = objectID(u.ID)
		bState.HumanPlayerState.setCommand(&unitCmd, bState)
	}

	if !anyRecipient {
		bState.CurrentMessage.text = "Ten rodzaj jednostki nie może naprawiać!"
		bState.CurrentMessage.duration = 60
	}

	bState.PendingCommand = nil
	bState.MouseState = mouseStateNormal
}

func handleMouseStateCasting(tileX, tileY uint8, bState *battleState) {
	cmd := bState.PendingCommand

	if cmd == nil {
		return
	}

	// Dobieramy dane z planszy
	cmd.Target = targetReference{
		Kind:     targetTile,
		Position: point{X: tileX, Y: tileY},
	}

	// Przekazujemy do węzła
	bState.HumanPlayerState.setCommand(cmd, bState)

	// Czyścimy
	bState.PendingCommand = nil
	bState.MouseState = mouseStateNormal
}

// @todo: tymczasowe ogarnianie drużynowych rozkazów. Muszę wrócić i poprawić!
// @todo: jak poprawnie obsługiwać całe drużyny? Jak dobierać, które przyciski dozwolone?
// w W3 była możliwość „tab” pomiędzy rodzajami jednostek w drużynie i dostawania dostępu
// do przycisków „rodzajowych”. Chyba muszę podobnie zrobić, bo mam miejsce tylko na
// pięć przycisków: atak(0), stop(1), czar1(2), czar2(3),naprawa(4) jeżeli coś innego będzie
// dodane to mam problem. Dodatkowo jest problem mieszania kontekstu bojowego z gospodarczym.
func handleMouseStateNormalPressed(tileX, tileY uint8, bState *battleState, iState inputState, pState *programState) {
	tileUnderCursor := &bState.Board.tiles[tileX][tileY]
	targetID, _ := tileUnderCursor.getTargetFromTile()

	if targetID != 0 {
		selectObjectByClick(tileX, tileY, bState, iState)
	} else {
		if !iState.IsShiftKeyDown {
			clearSelection(bState)
		}

		bState.DragContext.IsActive = true
		bState.DragContext.AnchorPos = clampDragPosition(iState.MousePosition, pState)
		// ↓↓↓ bez tego poprzednie współrzędne zaśmiecają rysowanie ramki.
		bState.DragContext.CurrentPos = bState.DragContext.AnchorPos
	}
}

// Obsługuje chwilę zwolnienia przycisku. Zatwierdzamy ramkę zaznaczania jeśli była stworzona.
func handleMouseStateNormalReleased(bState *battleState, iState inputState) {
	// 0. Gracz nie przeciągał, nie ma ramki do domknięcia.
	if !bState.DragContext.IsActive {
		return
	}

	// @reminder: trzeba wywalić bezpośrednie odwołanie do rl!
	distance := rl.Vector2Distance(bState.DragContext.AnchorPos, bState.DragContext.CurrentPos)

	if distance > dragThresholdPixels {
		performBoxSelection(bState.DragContext.AnchorPos, bState.DragContext.CurrentPos, bState, iState)
	}

	// Zwolniony przycisk myszy, obsłużyliśmy udane i nieudane zaznaczanie, kończymy.
	bState.DragContext.IsActive = false
}

func handleBoardInteraction(iState inputState, bState *battleState, pState *programState) {
	handledInitial, tileX, tileY := handleBoardInitialChecks(iState, bState, pState)

	if handledInitial {
		return
	}

	if handleBoardRightClick(iState, bState, tileX, tileY) {
		return
	}

	if iState.IsLeftMouseButtonPressed {
		switch bState.MouseState {
		case mouseStatePlaceConstruction:
			handleMouseStatePlacingConstruction(tileX, tileY, bState)
		case mouseStateWorking:
			handleMouseStateWorking(tileX, tileY, bState, iState)
		case mouseStateCasting:
			handleMouseStateCasting(tileX, tileY, bState)
		case mouseStateNormal:
			handleMouseStateNormalPressed(tileX, tileY, bState, iState, pState) // Dodano ps
		default:
			// nieobsługiwany stan myszy
		}

		return
	}
}

// clampDragPosition ogranicza pozycję ramki do obszaru planszy
func clampDragPosition(position rl.Vector2, pState *programState) rl.Vector2 {
	clamped := position

	// Ograniczenie do lewej/górnej krawędzi
	if clamped.X < 0 {
		clamped.X = 0
	}
	if clamped.Y < 0 {
		clamped.Y = 0
	}

	// Ograniczenie do prawej krawędzi (granica z UI)
	if clamped.X > pState.GameViewWidth {
		clamped.X = pState.GameViewWidth
	}

	// Ograniczenie do dolnej krawędzi
	if clamped.Y > pState.VirtualHeight {
		clamped.Y = pState.VirtualHeight
	}

	return clamped
}

func handleGameInput(bState *battleState, pState *programState, iState inputState) {
	virtualMouse := iState.MousePosition

	handleCameraScroll(iState, bState, pState)

	// Obsługa przeciągania ramki zaznaczania
	if bState.DragContext.IsActive {
		// Jeśli chcemy anulować to PPMem.
		if iState.IsRightMouseButtonPressed {
			bState.DragContext.IsActive = false

			return
		}
		// Zawsze aktualizuj pozycję końca ramki
		bState.DragContext.CurrentPos = clampDragPosition(virtualMouse, pState)

		// Obsługa zwolnienia przycisku myszy
		if iState.IsLeftMouseButtonReleased {
			handleMouseStateNormalReleased(bState, iState)

			return
		}

		// Blokuj inne zdarzenia podczas przeciągania
		return
	}

	// Obsługa UI
	if isMouseOverUI(virtualMouse, pState) {
		if iState.IsLeftMouseButtonPressed || iState.IsRightMouseButtonPressed ||
			iState.IsLeftMouseButtonDown || iState.IsLeftMouseButtonReleased {
			if handleGameUIClicks(iState, bState, pState) {
				return
			}
		}
	} else {
		// Obsługa planszy
		handleGameShortcuts(bState, iState)
		handleBoardInteraction(iState, bState, pState)
	}
}

// OBSŁUGA ZAZNACZANIA

func clearSelection(bState *battleState) {
	for _, currentUnit := range bState.Units {
		if currentUnit.Exists && currentUnit.IsSelected {
			currentUnit.IsSelected = false
		}
	}

	if bState.CurrentSelection.selection.Kind != targetNone {
		bState.CurrentSelection = selectionState{}
	}
}

// selectObjectByClick jest gorsze niż placki ziemniaczane
func selectObjectByClick(tileX, tileY uint8, bState *battleState, iState inputState) {
	currentTile := &bState.Board.tiles[tileX][tileY]
	tileAsPoint := point{X: tileX, Y: tileY}
	human := bState.HumanPlayerState
	visible := human.knowledge.stateAt(tileAsPoint) == visibilityVisible

	currentUnit := currentTile.unit
	currentBld := currentTile.building

	if currentUnit != nil && currentUnit.Owner != bState.PlayerID && !visible {
		currentUnit = nil
	}

	if currentBld != nil && !visible && currentBld.Owner != bState.PlayerID {
		if bldType, _ := human.knowledge.knownBuildingAt(tileAsPoint); bldType == buildingNone {
			currentBld = nil
		}
	}

	switch {
	case currentUnit.isAlive():
		selectUnitByClick(currentUnit, bState, iState)
	case currentBld.isAlive():
		selectBuildingByClick(currentBld, bState, iState)
	default:
		clearSelection(bState)
		bState.MouseState = mouseStateNormal
	}
}

// selectUnitByClick zaznacza jednostkę: obcą wyłącznie jako pojedynczy cel podglądu,
// własną jako nowe zaznaczenie lub przyłączenie do zaznaczenia jeżeli SHIFT wciśnięty
func selectUnitByClick(currentUnit *unit, bState *battleState, iState inputState) {
	if currentUnit.Owner != bState.PlayerID {
		clearSelection(bState)

		bState.CurrentSelection = selectionState{
			ownerID: currentUnit.Owner,
			selection: targetReference{
				Kind: targetUnit,
				ID:   uint(currentUnit.ID),
			},
		}

		bState.CurrentMessage.text = fmt.Sprintf("Wroga jednostka: %v", currentUnit.Type)
		bState.CurrentMessage.duration = 20
		bState.MouseState = mouseStateNormal

		return
	}

	if iState.IsShiftKeyDown {
		toggleUnitSelection(currentUnit, bState)
	} else {
		clearSelection(bState)
		currentUnit.IsSelected = true

		bState.CurrentSelection = selectionState{
			ownerID:   currentUnit.Owner,
			selection: targetReference{Kind: targetUnit, ID: uint(currentUnit.ID)},
		}
	}

	if currentUnit.IsSelected {
		switch currentUnit.Type {
		case unitCow:
			bState.CurrentMessage.text = "Muuu ?"
		case unitAxeman:
			bState.CurrentMessage.text = "Tak ?"
		default:
			bState.CurrentMessage.text = "Rozkaz?"
		}
		bState.CurrentMessage.duration = 20
	}
	bState.MouseState = mouseStateNormal
}

// @reminder: to chyba nie działa
func toggleUnitSelection(currentUnit *unit, bState *battleState) {
	currentUnit.IsSelected = !currentUnit.IsSelected

	if !currentUnit.IsSelected && bState.CurrentSelection.selection.ID == uint(currentUnit.ID) &&
		bState.CurrentSelection.selection.Kind == targetUnit {

		foundNewPrimary := false

		for _, u := range bState.Units {
			if u.Exists && u.IsSelected && u.Owner == bState.PlayerID {
				bState.CurrentSelection = selectionState{
					ownerID:   u.Owner,
					selection: targetReference{Kind: targetUnit, ID: uint(u.ID)},
				}

				foundNewPrimary = true

				break
			}
		}

		if !foundNewPrimary {
			bState.CurrentSelection = selectionState{}
		}
	} else if currentUnit.IsSelected && bState.CurrentSelection.selection.Kind == targetNone {
		bState.CurrentSelection = selectionState{
			ownerID:   currentUnit.Owner,
			selection: targetReference{Kind: targetUnit, ID: uint(currentUnit.ID)},
		}
	}
}

// selectBuildingByClick zaznacza budynek jako cel podglądu. Shift nie czyści bieżącego zaznaczenia.
func selectBuildingByClick(bld *building, bState *battleState, iState inputState) {
	if !iState.IsShiftKeyDown {
		clearSelection(bState)
	}

	bState.CurrentSelection = selectionState{
		ownerID:   bld.Owner,
		selection: targetReference{Kind: targetBuilding, ID: uint(bld.ID)},
	}
	bState.MouseState = mouseStateNormal

	// wczesny etap budowy jest pomijany
	// @reminder: po co mi w ogóle wypisywanie rodzaju budynku?!
	bldLabel := fmt.Sprintf("%v", bld.Type)
	if bld.IsUnderConstruction && bld.ConstructionPhase < constructionMid {
		bldLabel = "plac budowy"
	}
	if bld.Owner == bState.PlayerID {
		bState.CurrentMessage.text = "Moja budowla: " + bldLabel
	} else {
		bState.CurrentMessage.text = "Wroga budowla: " + bldLabel
	}
	bState.CurrentMessage.duration = 20
}

func performBoxSelection(startPosition, endPosistion rl.Vector2, bState *battleState, iState inputState) {
	worldStart := rl.GetScreenToWorld2D(startPosition, bState.GameCamera)
	worldEnd := rl.GetScreenToWorld2D(endPosistion, bState.GameCamera)

	minX := uint8(min(worldStart.X, worldEnd.X) / float32(tileWidth))
	maxX := uint8(max(worldStart.X, worldEnd.X) / float32(tileWidth))
	minY := uint8(min(worldStart.Y, worldEnd.Y) / float32(tileHeight))
	maxY := uint8(max(worldStart.Y, worldEnd.Y) / float32(tileHeight))

	if !iState.IsShiftKeyDown {
		clearSelection(bState)
	}

	var selectedCount int

	var firstSelectedUnit *unit

	for _, currentUnit := range bState.Units {
		if currentUnit.Exists && currentUnit.Owner == bState.PlayerID {
			if currentUnit.X >= minX && currentUnit.X <= maxX && currentUnit.Y >= minY && currentUnit.Y <= maxY {
				if iState.IsShiftKeyDown {
					currentUnit.IsSelected = !currentUnit.IsSelected
				} else {
					currentUnit.IsSelected = true
				}
			} else {
				if !iState.IsShiftKeyDown && currentUnit.IsSelected {
					currentUnit.IsSelected = false
				}
			}

			if currentUnit.IsSelected {
				selectedCount++

				if firstSelectedUnit == nil {
					firstSelectedUnit = currentUnit
				}
			}
		}
	}

	if selectedCount > 0 {
		bState.CurrentSelection = selectionState{
			ownerID:   firstSelectedUnit.Owner,
			selection: targetReference{Kind: targetUnit, ID: uint(firstSelectedUnit.ID)},
		}
	} else {
		clearSelection(bState)
	}
}

func handleMinimapInteraction(iState inputState, bState *battleState, pState *programState) bool {
	// Prostokąt minimapy obliczany dynamicznie!
	// ps.GameViewWidth to początek panelu UI.
	minimapRect := rl.NewRectangle(
		pState.GameViewWidth+minimapOffsetX,
		float32(0)+minimapOffsetY,
		mapDisplayWidth,
		mapDisplayHeight,
	)

	isMouseOverMinimap := rl.CheckCollisionPointRec(
		iState.MousePosition,
		minimapRect,
	)

	if iState.IsLeftMouseButtonReleased && bState.MapInitialClickPos.X != 0.0 {
		bState.IsMapDragging = false
		bState.MapInitialClickPos = rl.NewVector2(0.0, 0.0)
		bState.CameraTargetOnDragStart = rl.NewVector2(0.0, 0.0)

		return true
	}

	if !isMouseOverMinimap && !bState.IsMapDragging {
		return false
	}

	// Przekazujemy ps do clamping
	if handleMinimapLeftMouse(iState, bState, minimapRect, pState) {
		return true
	}

	if isMouseOverMinimap {
		if handleMinimapRightMouse(iState, bState, minimapRect) {
			return true
		}
	}

	return false
}

func handleMinimapLeftMouse(iState inputState, bState *battleState, minimapRect rl.Rectangle, pState *programState) bool {
	fullMapPixelWidth := float32(uint16(boardMaxX) * uint16(tileWidth))
	fullMapPixelHeight := float32(uint16(boardMaxY) * uint16(tileHeight))
	scaleX := fullMapPixelWidth / mapDisplayWidth
	scaleY := fullMapPixelHeight / mapDisplayHeight

	if iState.IsLeftMouseButtonPressed {
		clickedX := (iState.MousePosition.X - minimapRect.X) * scaleX
		clickedY := (iState.MousePosition.Y - minimapRect.Y) * scaleY
		bState.GameCamera.Target = rl.NewVector2(clickedX, clickedY)

		// Clamping używa dynamicznych wymiarów
		clampCameraTarget(&bState.GameCamera, fullMapPixelWidth, fullMapPixelHeight,
			pState.GameViewWidth, pState.VirtualHeight)

		bState.MapInitialClickPos = iState.MousePosition
		bState.CameraTargetOnDragStart = bState.GameCamera.Target
		bState.IsMapDragging = false
		return true
	}

	if iState.IsLeftMouseButtonDown && bState.MapInitialClickPos.X != 0.0 {
		if !bState.IsMapDragging &&
			rl.Vector2Distance(bState.MapInitialClickPos, iState.MousePosition) > minimapClickDragThreshold {
			bState.IsMapDragging = true
		}

		if bState.IsMapDragging {
			deltaX := (iState.MousePosition.X - bState.MapInitialClickPos.X) * scaleX
			deltaY := (iState.MousePosition.Y - bState.MapInitialClickPos.Y) * scaleY
			bState.GameCamera.Target.X = bState.CameraTargetOnDragStart.X + deltaX
			bState.GameCamera.Target.Y = bState.CameraTargetOnDragStart.Y + deltaY

			// Clamping używa dynamicznych wymiarów
			clampCameraTarget(&bState.GameCamera, fullMapPixelWidth, fullMapPixelHeight,
				pState.GameViewWidth, pState.VirtualHeight)

			return true
		}
	}

	return false
}

func handleMinimapRightMouse(iState inputState, bState *battleState, minimapRect rl.Rectangle) bool {
	if !iState.IsRightMouseButtonPressed {
		return false
	}
	if len(bState.getSelectedUnits()) == 0 {
		return true
	}
	scaleX := float32(uint16(boardMaxX)*uint16(tileWidth)) / mapDisplayWidth
	scaleY := float32(uint16(boardMaxY)*uint16(tileHeight)) / mapDisplayHeight
	worldX := float64(iState.MousePosition.X-minimapRect.X) * float64(scaleX)
	worldY := float64(iState.MousePosition.Y-minimapRect.Y) * float64(scaleY)
	tileX := uint8(math.Min(math.Max(worldX/float64(tileWidth), 0), float64(boardMaxX-1)))
	tileY := uint8(math.Min(math.Max(worldY/float64(tileHeight), 0), float64(boardMaxY-1)))

	// To samo wywołanie, co przy klikaniu w planszę. Ujednolica sprawdzenia.
	return handleBoardRightClick(iState, bState, tileX, tileY)
}

func clampCameraTarget(camera *rl.Camera2D, mapPixelWidth, mapPixelHeight, viewPixelWidth, viewPixelHeight float32) {
	halfViewWidth := (viewPixelWidth / 2.0) / camera.Zoom
	halfViewHeight := (viewPixelHeight / 2.0) / camera.Zoom

	minTargetX := halfViewWidth
	maxTargetX := mapPixelWidth - halfViewWidth
	minTargetY := halfViewHeight
	maxTargetY := mapPixelHeight - halfViewHeight

	if mapPixelWidth < viewPixelWidth/camera.Zoom {
		camera.Target.X = mapPixelWidth / 2.0
	} else {
		camera.Target.X = float32(math.Max(float64(camera.Target.X), float64(minTargetX)))
		camera.Target.X = float32(math.Min(float64(camera.Target.X), float64(maxTargetX)))
	}

	if mapPixelHeight < viewPixelHeight/camera.Zoom {
		camera.Target.Y = mapPixelHeight / 2.0
	} else {
		camera.Target.Y = float32(math.Max(float64(camera.Target.Y), float64(minTargetY)))
		camera.Target.Y = float32(math.Min(float64(camera.Target.Y), float64(maxTargetY)))
	}
}
