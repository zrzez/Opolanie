package main

import (
	"math"
)

// cow.go

// Konfiguracja zachowania krowy.
const (
	fullUdderAmount = 100 // Pojemność wymion
)

func (u *unit) handleGrazeCommand(pathfindingBudget int, bState *battleState) {
	if u.isAtTarget() {
		if !u.canActNow() {
			return
		}

		if u.tryEatGrass(bState) {
			u.enterState(stateGrazing)
			u.setActionTimings(actGraze)

			return
		}

		// Wyżarta / nie trawa → wybierz co dalej.
		u.evaluateCowDecision(bState)

		return
	}

	u.move(pathfindingBudget, bState)
}

func (u *unit) handleMilkingCommand(pathfindingBudget int, bState *battleState) {
	if u.BelongsTo == nil || !u.BelongsTo.Exists {
		u.evaluateCowDecision(bState)

		return
	}

	milkingSpot := u.BelongsTo.OccupiedTiles[2]

	// W punkcie dojenia: przelej mleko.
	if u.X == milkingSpot.X && u.Y == milkingSpot.Y {
		if !u.canActNow() {
			return
		}

		u.performMilkingAction(bState)

		if u.Udder == 0 {
			u.evaluateCowDecision(bState)

			return
		}

		u.enterState(stateMilking)
		u.setActionTimings(actMilking)

		return
	}

	// Punkt zajęty → stań pod oborą i czekaj cierpliwie.
	spotTile := &bState.Board.tiles[milkingSpot.X][milkingSpot.Y]
	if spotTile.unit != nil && spotTile.unit.ID != u.ID {
		if u.Approach == milkingSpot {
			waiting := u.findBestMilkingApproach(bState)

			if waiting != milkingSpot {
				u.Approach = waiting
				u.Target = targetReference{Kind: targetTile, Position: waiting}
				u.invalidatePathForRecalculation()
			}
		}

		if !u.isAtTarget() {
			u.move(pathfindingBudget, bState)

			return
		}

		u.enterState(stateWaitingForMilking)
		u.facePoint(milkingSpot)

		return
	}

	// Wolny → podejdź do punktu.
	u.Approach = milkingSpot
	u.Target = targetReference{Kind: targetTile, Position: milkingSpot}
	u.enterState(stateMoving)
	u.invalidatePathForRecalculation()
	u.move(pathfindingBudget, bState)
}

// Decyduje co robić
func (u *unit) evaluateCowDecision(bState *battleState) {
	// 1. Upewniamy się, że krowa ma oborę
	if u.BelongsTo == nil || !u.BelongsTo.Exists {
		u.electNewBarn(bState)
	}

	// 2. Pełne wymiona - idziemy do obory
	if u.Udder >= fullUdderAmount {
		if u.BelongsTo != nil {
			approachTile := u.findBestMilkingApproach(bState)

			u.Command = cmdUMilking
			u.Target = targetReference{Kind: targetTile, Position: approachTile}
			u.Approach = approachTile
			u.enterState(stateMoving)
			u.invalidatePathForRecalculation()

			return
		}

		// Brak obory, a pełne wymiona
		// „osoba krowia w kryzysie bezoborowości”.
		u.setIdleWithReason("brak obory dla pełnych wymion")

		return
	}

	// 3. Szukamy trawy
	grassTile, found := findReachableGrass(u, bState)
	if found {
		u.Command = cmdUGraze
		u.Target = targetReference{Kind: targetTile, Position: grassTile}
		u.Approach = grassTile
		u.enterState(stateMoving)
		u.invalidatePathForRecalculation()

		return
	}

	// 4. Brak trawy - wracamy pod oborę, bo Boczek wszystko zeżarł.
	// @reminder: to chyba się kłóci z z szukaniem trawy przez błądzenie.
	if u.BelongsTo != nil {
		u.returnToBarnArea(bState)
	} else {
		u.setIdleWithReason("brak trawy i brak obory")
	}
}

// Awaryjny powrót w pobliże obory, gdy nie ma trawy
func (u *unit) returnToBarnArea(bState *battleState) {
	coords := bState.Board.bldNeighborCoords(u.BelongsTo)

	var bestX, bestY uint8

	minPathLen := math.MaxInt32
	found := false

	for _, coord := range coords {
		if bState.Board.tiles[coord.X][coord.Y].isWalkable && bState.Board.tiles[coord.X][coord.Y].unit == nil {
			tempPath := findPath(bState, u, u.X, u.Y, coord.X, coord.Y, u.Path)
			if tempPath != nil && len(tempPath) < minPathLen {
				minPathLen = len(tempPath)
				bestX, bestY = coord.X, coord.Y
				found = true
			}
		}
	}

	if found {
		u.Command = cmdUMove
		u.Target = targetReference{Kind: targetTile, Position: point{X: bestX, Y: bestY}}
		u.Approach = point{X: bestX, Y: bestY}
		u.enterState(stateMoving)
		u.invalidatePathForRecalculation()
	} else {
		u.setIdleWithReason("brak trawy i brak miejsca przy oborze")
	}
}

var barnNeighboorBuffer [48]point

func (u *unit) findBestMilkingApproach(bState *battleState) point {
	milkingSpot := &bState.Board.tiles[u.BelongsTo.OccupiedTiles[2].X][u.BelongsTo.OccupiedTiles[2].Y]

	// W najsampierw sprawdzamy, czy da się pójść bezpośrednio w miejsce dojenia
	if isWalkableUnit(bState.Board, milkingSpot.x, milkingSpot.y, u) && milkingSpot.unit == nil && !milkingSpot.isBurning {
		return point{X: milkingSpot.x, Y: milkingSpot.y}
	}

	// Jeżeli tutaj dotarliśmy to miejsce dojenia jest zajęte więc musimy przeszukać potencjane kafelki
	offsets := [48][2]int{
		{-3, -3}, {-2, -3}, {-1, -3}, {0, -3}, {1, -3}, {2, -3},
		{3, -3}, {-3, -2}, {-2, -2}, {-1, -2}, {0, -2}, {1, -2},
		{2, -2}, {3, -2}, {-3, -1}, {-2, -1}, {-1, -1}, {0, -1},
		{1, -1}, {2, -1}, {3, -1}, {-3, 0}, {-2, 0}, {-1, 0},
		{1, 0}, {2, 0}, {3, 0}, {-3, 1}, {-2, 1}, {-1, 1},
		{0, 1}, {1, 1}, {2, 1}, {3, 1}, {-3, 2}, {-2, 2},
		{-1, 2}, {0, 2}, {1, 2}, {2, 2}, {3, 2}, {-3, 3},
		{-2, 3}, {-1, 3}, {0, 3}, {1, 3}, {2, 3}, {3, 3},
	}

	// 3. Tworzymy listę współrzędnych mieszczących się
	//    w planszy
	var coordsIndex uint8
	// 4. Sprawdzamy, czy potencjalne wspołrzędne w rzeczywistości
	//    mieszczą się w planszy
	for _, offset := range offsets {
		// Tworzymy potencjalne współrzędne sąsiada
		electedTileX := int(milkingSpot.x) + offset[0]
		electedTileY := int(milkingSpot.y) + offset[1]

		// czy mamy poprawny X
		if electedTileX >= 0 && electedTileX < int(boardMaxX) &&
			// oraz Y
			electedTileY >= 0 && electedTileY < int(boardMaxY) {
			// Obie współrzędne są poprawnymi współrzędnymi kafelków więc
			// dodajemy do listy prawidłowych współrzędnych
			barnNeighboorBuffer[coordsIndex] = point{
				X: uint8(electedTileX),
				Y: uint8(electedTileY),
			}

			coordsIndex++
		}
	}

	// Odsiewamy kafelki, które są wolne i przechodne.
	var validCoords []point

	for index := range coordsIndex {
		coord := barnNeighboorBuffer[index]
		coordTile := &bState.Board.tiles[coord.X][coord.Y]

		if coordTile.isWalkable && coordTile.unit == nil && !coordTile.isBurning {
			validCoords = append(validCoords, coord)
		}
	}

	// Jeśli nic nie znaleźliśmy to idziemy w ciemno do dojarni.
	// Może po drodze się zwolni
	if len(validCoords) == 0 {
		return point{X: milkingSpot.x, Y: milkingSpot.y}
	}

	// Szukamy kafelka dającego najmniejszą odelgłość
	best := validCoords[0]
	bestDistance := chebyshev(point{X: milkingSpot.x, Y: milkingSpot.y}, best)
	ties := 1

	for _, coord := range validCoords[1:] {
		d := chebyshev(point{X: milkingSpot.x, Y: milkingSpot.y}, coord)

		if d < bestDistance {
			best = coord
			bestDistance = d
			ties = 1
		} else if d == bestDistance {
			ties++

			if rng.Intn(ties) == 0 {
				best = coord
			}
		}
	}

	return best
}

// oblicza odległość Czebyszewa pomiędzy dwoma punktami na planszy.
func chebyshev(a, b point) uint8 {
	dx := max(int(a.X), int(b.X)) - min(int(a.X), int(b.X))
	dy := max(int(a.Y), int(b.Y)) - min(int(a.Y), int(b.Y))

	return uint8(max(dx, dy))
}

// Odpowiada za obsłużenie wszystkich przypadków przy wypasaniu krowy.
func (u *unit) tryEatGrass(bState *battleState) bool {
	currentTile := &bState.Board.tiles[u.X][u.Y]

	// Jeśli nie trawa, to wychodzimy
	if !isGrass(currentTile.textureID) {
		return false
	}

	var milkGain uint8

	switch {
	// Pełna trawa
	case !currentTile.isGrazed:
		currentTile.isGrazed = true
		currentTile.grazedOverlayID = uint8(spriteGrassGrazed)
		milkGain = milkGainHealthyGrass
	// Nadgryziona trawa
	case uint16(currentTile.grazedOverlayID) == spriteGrassGrazed:
		currentTile.grazedOverlayID = uint8(spriteGrassStubbed)
		milkGain = milkGainGrazedGrass
	// Wyżarta w pełni lub coś innego czego nie przewidziałem
	default:
		return false
	}

	u.Udder = min(u.Udder+milkGain, fullUdderAmount)

	return true
}

// =====================
// Pomagierzy
// =====================

// Przekazuje mleko do gracza.
func (u *unit) performMilking(ownerState *playerState) uint16 {
	if u.Udder == 0 {
		return 0
	}

	// 1. Ustal porcję przekazu
	amountToTransfer := uint16(min(u.Udder, milkingSpeed))

	// 2. Sprawdź miejsce w magazynie
	spaceInBarn := max(ownerState.MaxMilk-ownerState.Milk, 0)

	// 3. Ustal ile można przenieść za jednym razem
	amountToTransfer = min(amountToTransfer, spaceInBarn)

	// 4. Wykonaj transfer
	ownerState.Milk += amountToTransfer
	u.Udder -= uint8(amountToTransfer)

	return amountToTransfer
}

// Wykonuje czynność oddania mleka, gdy stoi w punkcie dojenia.
func (u *unit) performMilkingAction(bState *battleState) uint16 {
	ownerState := bState.getPlayerState(u.Owner)

	return u.performMilking(ownerState)
}

// Przypisuje krowę do innej obory danego gracza jeżeli takowa istnieje
// Ponieważ gracz/komputer może postawić nową, to może za którymś razem się uda.
func (u *unit) electNewBarn(bState *battleState) {
	for _, bld := range bState.Buildings {
		if bld == nil || !bld.Exists || bld.Type != buildingBarn || bld.Owner != u.Owner || bld.IsUnderConstruction {
			continue
		}

		u.BelongsTo = bld
	}
}

const maxGrassSearchSteps int8 = 3

func findReachableGrass(u *unit, bState *battleState) (point, bool) {
	foundGrass := findReachableGrassBFS(u, bState, maxGrassSearchSteps)

	switch {
	case len(foundGrass.full1) > 0:
		return foundGrass.full1[rng.Intn(len(foundGrass.full1))], true
	case len(foundGrass.grazed1) > 0:
		return foundGrass.grazed1[rng.Intn(len(foundGrass.grazed1))], true
	case len(foundGrass.full2) > 0:
		return foundGrass.full2[rng.Intn(len(foundGrass.full2))], true
	case len(foundGrass.grazed2) > 0:
		return foundGrass.grazed2[rng.Intn(len(foundGrass.grazed2))], true
	case len(foundGrass.full3) > 0:
		return foundGrass.full3[rng.Intn(len(foundGrass.full3))], true
	case len(foundGrass.grazed3) > 0:
		return foundGrass.grazed3[rng.Intn(len(foundGrass.grazed3))], true
	case len(foundGrass.fallback) > 0:
		return foundGrass.fallback[rng.Intn(len(foundGrass.fallback))], true
	default:
		return point{}, false
	}
}

type tileSearchState struct {
	x, y  int8
	steps int8
}

type categorizedGrass struct {
	full1, full2, full3       []point
	grazed1, grazed2, grazed3 []point
	fallback                  []point
}

func findReachableGrassBFS(u *unit, bState *battleState, maxCowSteps int8) categorizedGrass {
	var collectedTiles categorizedGrass

	// Krowę można wypasać jedynie na wcześniej poznanych miejscach
	// @todo: @reminder: krowa ma to w nosie!!! muszę naprawić później 01.01.2027
	var ownerK *boardKnowledge
	switch u.Owner {
	case bState.HumanPlayerState.PlayerID:
		ownerK = &bState.HumanPlayerState.knowledge
	case bState.AIEnemyState.PlayerID:
		ownerK = &bState.AIEnemyState.knowledge
	}

	// Siatka 7x7 wokół krowy
	var cowCheckedTiles [7][7]bool
	cowCheckedTiles[3][3] = true // bieżące położenie krowy

	tilesToCheck := make([]tileSearchState, 0, 49)
	tilesToCheck = append(tilesToCheck, tileSearchState{x: int8(u.X), y: int8(u.Y), steps: 0})

	for len(tilesToCheck) > 0 {
		currentTilePosition := tilesToCheck[0]
		tilesToCheck = tilesToCheck[1:]

		// jeśli zaszliśmy za daleko, to pomijamy
		if currentTilePosition.steps >= maxCowSteps {
			continue
		}

		nextCowSteps := currentTilePosition.steps + 1

		for columnStep := int8(-1); columnStep <= 1; columnStep++ {
			for rowStep := int8(-1); rowStep <= 1; rowStep++ {
				// jeśli jesteśmy na miejscu szukającej krowy, to pomijamy
				if rowStep == 0 && columnStep == 0 {
					continue
				}

				// Współrzędne pola/kafelka na planszy; bezwzględna współrzędna
				globalX := currentTilePosition.x + rowStep
				globalY := currentTilePosition.y + columnStep

				// Współrzędna względem krowy; względna współrzędna;
				// Pilnuje, czy wychodzimy poza kwadrat 7na7
				localX := globalX - int8(u.X) + 3
				localY := globalY - int8(u.Y) + 3

				// Ograniczenie aby nie wyjść poza przeszukiwany obszar
				if localX < 0 || localX >= 7 || localY < 0 || localY >= 7 {
					continue
				}

				// Już odwiedzone kafelki pomijamy
				if cowCheckedTiles[localX][localY] {
					continue
				}

				// Oznaczamy kafelek jako odwiedzony
				cowCheckedTiles[localX][localY] = true

				// Sprawdzenie, czy można na nim stanąć
				if !bState.Board.isValidWalkableTile(globalX, globalY) || bState.Board.tiles[globalX][globalY].isBurning {
					continue
				}

				// Jeżeli dany kafelek nigdy wcześniej nie był odwiedzony, to krowa się tam nie wszęda sama
				if ownerK != nil && ownerK.stateAt(point{X: uint8(globalX), Y: uint8(globalY)}) == visibilityUnexplored {
					continue
				}

				candidatePoint := point{X: uint8(globalX), Y: uint8(globalY)}
				collectedTiles.fallback = append(collectedTiles.fallback, candidatePoint)

				// Podział kafelka według soczystości trawy
				electedTile := &bState.Board.tiles[globalX][globalY]
				if isGrass(electedTile.textureID) {
					if !electedTile.isGrazed {
						switch nextCowSteps {
						case 1:
							collectedTiles.full1 = append(collectedTiles.full1, candidatePoint)
						case 2:
							collectedTiles.full2 = append(collectedTiles.full2, candidatePoint)
						case 3:
							collectedTiles.full3 = append(collectedTiles.full3, candidatePoint)
						}
					} else if uint16(electedTile.grazedOverlayID) == spriteGrassGrazed {
						switch nextCowSteps {
						case 1:
							collectedTiles.grazed1 = append(collectedTiles.grazed1, candidatePoint)
						case 2:
							collectedTiles.grazed2 = append(collectedTiles.grazed2, candidatePoint)
						case 3:
							collectedTiles.grazed3 = append(collectedTiles.grazed3, candidatePoint)
						}
					}
				}

				// Dodajemy wyłącznie kafelki przechodnie i mieszczące się w planszy
				tilesToCheck = append(tilesToCheck, tileSearchState{x: globalX, y: globalY, steps: nextCowSteps})
			}
		}
	}

	return collectedTiles
}

// @reminder: używam tej funkcji w miejscu, które już gwarantuje, że u.Exists.
func (bState *battleState) handleCowFlee(u *unit) {
	if !u.wasAttacked || u.Type != unitCow {
		return
	}

	u.wasAttacked = false

	fleeCoords, found := bState.findCowFleeDestination(u)
	if !found {
		u.fleeBurningTile(bState)
		u.Command = cmdUFlee

		return
	}

	cmd := &command{
		ActionType: cmdUFlee,
		Target:     targetReference{Kind: targetBuilding, Position: fleeCoords},
	}

	u.addUnitCommand(cmd, bState)
}

func (bState *battleState) findCowFleeDestination(u *unit) (point, bool) {
	// 1. Sprawdzenie przynależnej obory
	if u.BelongsTo != nil && u.BelongsTo.Exists {
		if fleeCoords, ok := bState.Board.electSpawnTile(u.BelongsTo); ok {
			return fleeCoords, true
		}
	}

	// 2. Szukanie innego budynku lub budowli
	return bState.findFallbackFleeSpot(u)
}

func (bState *battleState) findFallbackFleeSpot(u *unit) (point, bool) {
	var bestCoords point
	priority := 0 // 0 - brak, 1 - zwykły budynek, 2 - budynek główny

	for _, bld := range bState.Buildings {
		if bld.Owner != u.Owner || !bld.Exists || bld.Type == buildingPalisade || bld.Type == buildingBridge {
			continue
		}

		fleeCoords, ok := bState.Board.electSpawnTile(bld)
		if !ok {
			continue
		}

		switch bld.Type {
		case buildingBarn:
			// Byle obora kończy poszukiwania
			return fleeCoords, true

		case buildingMain:
			if priority < 2 {
				bestCoords = fleeCoords
				priority = 2
			}

		default:
			// Dowolny inny budynek lub budowla
			if priority < 1 {
				bestCoords = fleeCoords
				priority = 1
			}
		}
	}

	return bestCoords, priority > 0
}
