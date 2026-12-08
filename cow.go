package main

import (
	"fmt"
	"log"
	"math"
)

// cow.go

// Konfiguracja zachowania krowy.
const (
	eatingDelay           = 12  // Czas trwania jedzenia jednej kępki
	fullUdderAmount       = 100 // Pojemność wymion
	milkingSpeed    uint8 = 3   // celuję w 1,6 sekundy dojenia
)

// @todo: @reminder: zwinę to później w MSS dla wszystkich jednostek, bo tutaj nie bardzo
//   jest sens trzymać osobno. O ile dobrze rozumiem - 29.10.2026
func (u *unit) handleCowBehavior(pathfindingBudget int, bState *battleState) {
	// 0. Obsługa techniczna, opóźnienia i blokady
	if u.Delay > 0 {
		u.Delay--

		return
	}

	// 1. Ucieczka
	if u.Command == cmdUFlee {
		if u.isAtTarget() {
			u.setIdle()
		} else {
			u.move(pathfindingBudget, bState)
		}

		return
	}

	// 2. Tryb: "Stać bezmyślnie", rozkaz od gracza
	// @todo: muszę to wypróbować i zobaczyć, jak to wyłączyć, krowa nie może w nieskończoność stać bezczynnie
	if u.Command == cmdUStop {
		// @reminder: jedyne użycie idleCow. Pewnie do zastąpienia zwykłym idle
		u.idleCow()

		return
	}

	// 3. Faza: Obora, pełne wymiona lub ucieczka
	if u.Udder >= fullUdderAmount || u.Command == cmdBMilking {
		u.milkCowPhase(pathfindingBudget, bState)

		return
	}

	// 4. Faza: Wypasanie
	// Obejmuje też tryb CMD_GRAZE i CMD_IDLE (szukanie jedzenia) to może być problematyczne dla 1.
	u.grazeCowPhase(pathfindingBudget, bState)
}

// Fazy zachowania

// Tryb 0: Krowa stoi i nic nie robi.
func (u *unit) idleCow() {
	if u.State != stateIdle {
		u.setIdle()
	}
}

func (u *unit) milkMove(pathfindingBudget int, bState *battleState) {
	if u.X == u.Approach.X && u.Y == u.Approach.Y {
		return
	}

	if len(u.Path) == 0 || u.PathIndex >= len(u.Path) {
		if pathfindingBudget >= maxPathfindingBudget {
			return
		}
		path := findPath(bState.Board, u, u.X, u.Y, u.Approach.X, u.Approach.Y, u.Path)
		if path == nil {
			return
		}
		u.Path = path
		u.PathIndex = 1
	}

	if u.PathIndex >= len(u.Path) {
		return
	}

	next := u.Path[u.PathIndex]
	if u.canMoveTo(next.X, next.Y, bState.Board) {
		u.executeMove(next.X, next.Y, bState.Board)
		u.Delay = u.MaxDelay
		u.NoMoveTicks = 0
	}
	// zablokowane? nic nie robimy
}

// Faza 1: Logika związana z oborą.
func (u *unit) milkCowPhase(pathfindingBudget int, bState *battleState) {
	// 0. Sprawdzamy, czy jest obora
	if u.BelongsTo == nil || !u.BelongsTo.Exists {
		u.electNewBarn(bState)

		if u.BelongsTo == nil {
			u.setIdleWithReason("brak swojskiej obory")

			return
		}
	}

	milkingSpot := u.BelongsTo.OccupiedTiles[2]
	spotTile := &bState.Board.Tiles[milkingSpot.X][milkingSpot.Y]

	isSpotFree := spotTile.Unit == nil || spotTile.Unit.ID == u.ID
	isOnSpot := u.X == spotTile.X && u.Y == spotTile.Y
	isAtApproach := u.X == u.Approach.X && u.Y == u.Approach.Y

	switch u.State {
	case stateMilking:
		// Jesteśmy w oborze i jest wszystko dobrze
		u.performMilkingAction(pathfindingBudget, bState)
	case stateMoving:
		if isOnSpot {
			// Weszliśmy do obory! Z
			u.State = stateMilking
			u.setAnimationType()
			u.clearPath()
			u.performMilkingAction(pathfindingBudget, bState)
		} else if isAtApproach {
			// No to się doczekaliśmy
			u.State = stateWaitingForMilking
			u.setAnimationType()
			u.clearPath()
			u.Delay = 0
		} else if !isSpotFree && u.Approach == milkingSpot {
			// Panie Boczej, wyłaź pan!
			u.State = stateWaitingForMilking
			u.setAnimationType()
			u.clearPath()
		} else {
			// Trzeba się ruszyć pod oborę
			u.milkMove(pathfindingBudget, bState)
		}

	case stateWaitingForMilking, stateWaiting, stateIdle:
		// Siedzimy, czekamy, będzie dobrze
		if isSpotFree {
			// Zwolniło się!
			u.Command = cmdBMilking
			u.Target = targetReference{Kind: targetTile, Position: milkingSpot}
			u.Approach = milkingSpot
			u.State = stateMoving
			u.setAnimationType()
			u.invalidatePathForRecalculation()
		} else {
			// Ile można tam siedzieć!
			u.facePoint(milkingSpot)
		}

	default:
		// Zaczynamy szukać obory
		approachTile := u.findBestMilkingApproach(bState)

		u.Command = cmdBMilking
		u.Target = targetReference{Kind: targetTile, Position: approachTile}
		u.Approach = approachTile
		u.State = stateMoving
		u.setAnimationType()
		u.invalidatePathForRecalculation()
	}
}

func (u *unit) findBestMilkingApproach(bState *battleState) point {
	coords := bState.Board.bldNeighborCoords(u.BelongsTo)

	validCoords := make([]point, 0, len(coords))

	for _, coord := range coords {
		electedTile := &bState.Board.Tiles[coord.X][coord.Y]

		if electedTile.IsWalkable && electedTile.Unit == nil && !electedTile.IsBurning {
			validCoords = append(validCoords, coord)
		}
	}

	// Jeżeli wszystkie sąsiadujące są zajęte, to losujemy coś
	if len(validCoords) == 0 {
		return u.BelongsTo.OccupiedTiles[2]

	}

	best, err := findBestReachableTile(u, validCoords, bState.Board)
	if err != nil {
		return u.BelongsTo.OccupiedTiles[2]
	}

	return best
}

// Faza 2 i 3: Logika wypasania
func (u *unit) grazeCowPhase(pathfindingBudget int, bState *battleState) {
	// Krok A: Jeśli stoimy na trawie → jedz - 12.09.2026 sprawdzone i posprzątane
	if u.tryEatGrass(bState) {
		return
	}

	// @reminder: wygląda jak coś co powinno być ogarnięte w MSS jak u innych jednostek
	// Jeśli mamy rozkaz ruchu (np. gracz kliknął), a nie doszliśmy → idź
	if u.Command == cmdUMove && !u.isAtTarget() {
		u.move(pathfindingBudget, bState)

		return
	}

	// @reminder: wygląda jak coś co powinno być ogarnięte w MSS jak u innych jednostek
	// Krok B: Jeśli nie jemy, a jesteśmy w ruchu → idź dalej
	if u.State == stateMoving && !u.isAtTarget() {
		u.move(pathfindingBudget, bState)

		return
	}

	// Krok C: Znajdź nowy kawałek trawy - @todo: ogarnij
	u.findNewPasture(pathfindingBudget, bState)
}

const (
	milkGainHealthyGrass = 25
	milkGainGrazedGrass  = 13
)

// Odpowiada za obsłużenie wszystkich przypadków przy wypasaniu krowy.
func (u *unit) tryEatGrass(bState *battleState) bool {
	currentTile := &bState.Board.Tiles[u.X][u.Y]

	// Jeśli nie trawa, to wychodzimy
	if !isGrass(currentTile.TextureID) {
		return false
	}

	var milkGain uint8

	switch {
	// Pełna trawa
	case !currentTile.IsGrazed:
		currentTile.IsGrazed = true
		currentTile.GrazedOverlayID = uint8(spriteGrassGrazed)
		milkGain = milkGainHealthyGrass
	// Nadgryziona trawa
	case uint16(currentTile.GrazedOverlayID) == spriteGrassGrazed:
		currentTile.GrazedOverlayID = uint8(spriteGrassStubbed)
		milkGain = milkGainGrazedGrass
	// Wyżarta w pełni lub coś innego czego nie przewidziałem
	default:
		fmt.Println("tryEatGrass(), przełącznik, przypadek domyślny zwraca false")

		return false
	}

	u.State = stateGrazing
	u.setAnimationType()
	u.Udder = min(u.Udder+milkGain, fullUdderAmount)
	u.Delay = eatingDelay

	return true
}

// Szuka nowej trawy i wydaje rozkaz ruchu.
func (u *unit) findNewPasture(pathfindingBudget int, bState *battleState) {
	//   ↓↓ zwraca true dla „fallback” czyli braku trawy do wypasania krowy!
	//   ↓↓ czyli jest niekonsekwencja z dalszą częścią kodu.
	grassTile, found := findReachableGrass(u, bState)
	fmt.Printf("Znalazłem trawę %d,%d", grassTile.X, grassTile.Y)

	if found {
		u.addAndMove(pathfindingBudget, cmdUGraze, grassTile.X, grassTile.Y, 0, bState, "Znalazłam trawę.")
	} else {
		// Nie ma trawy -> Wróć pod oborę i czekaj
		u.returnToBarnArea(pathfindingBudget, bState)
	}
}

// =====================
// Pomagierzy
// =====================

// Awaryjny powrót w pobliże obory, gdy nie ma trawy
func (u *unit) returnToBarnArea(pathfindingBudget int, bState *battleState) {
	u.setIdleWithReason("brak trawy w zasięgu")
	if u.BelongsTo != nil {
		coords := bState.Board.bldNeighborCoords(u.BelongsTo)
		var bestX, bestY uint8
		minPathLen := math.MaxInt32
		var found bool

		for _, coord := range coords {
			if bState.Board.Tiles[coord.X][coord.Y].IsWalkable && bState.Board.Tiles[coord.X][coord.Y].Unit == nil {
				tempPath := findPath(bState.Board, u, u.X, u.Y, coord.X, coord.Y, u.Path)

				if tempPath != nil && len(tempPath) < minPathLen {
					minPathLen = len(tempPath)
					bestX, bestY = coord.X, coord.Y
					found = true
				}
			}
		}
		if found {
			u.addAndMove(pathfindingBudget, cmdUMove, bestX, bestY, 0, bState, "Wracam pod oborę (brak paszy).")
		}
	}
}

// Pomocnik do wykonania ruchu
func (u *unit) addAndMove(pathfindingBudget int, cmdType commandType, x, y uint8, id objectID, bState *battleState, logMsg string) {
	if u.Command != cmdType || u.Target.Position.X != x || u.Target.Position.Y != y {
		if logMsg != "" {
			log.Printf("unit %d (COW): %s", u.ID, logMsg)
		}

		cmd := &command{
			ActionType: cmdType,
			Target:     targetReference{Kind: targetTile, Position: point{X: x, Y: y}},
		}
		u.addUnitCommand(cmd, bState)
	}

	u.move(pathfindingBudget, bState)
}

// Przekazuje mleko do gracza.
func (u *unit) performMilking(bState *battleState) uint16 {
	if u.Udder == 0 {
		return 0
	}

	ownerState := bState.HumanPlayerState
	if u.Owner == bState.AIPlayerID {
		ownerState = bState.AIEnemyState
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

// Wykonuje czynność oddania mleka (gdy stoi w punkcie dojenia).
func (u *unit) performMilkingAction(pathfindingBudget int, bState *battleState) {
	transferredMilk := u.performMilking(bState)

	if transferredMilk > 0 {
		u.State = stateMilking
		// Logujemy postęp co jakiś czas lub przy zmianie
		log.Printf("Przed dojeniem MILK %d, MAX_MILK %d", bState.HumanPlayerState.Milk, bState.HumanPlayerState.MaxMilk)
		log.Printf("Krowa %d: oddaje mleko... (%d/%d)", u.ID, u.Udder, fullUdderAmount)
		log.Printf("Po dojeniu MILK %d, MAX_MILK %d", bState.HumanPlayerState.Milk, bState.HumanPlayerState.MaxMilk)

		if u.Udder <= 0 {
			// Pusta → Koniec dojenia → Idź na pastwisko
			// To nadpisze CMD_FLEE na CMD_GRAZE/CMD_MOVE
			log.Printf("Krowa %d nie ma już mleka %d. Idzie się paść.", u.ID, u.Udder)
			u.grazeCowPhase(pathfindingBudget, bState)
		} else {
			// Nadal ma mleko → MUSI ZOSTAĆ w OBORZE
			// Ustawiamy CMD_FLEE, aby handleCowBehavior w następnej klatce
			// skierowało nas ponownie do milkCowPhase zamiast na pastwisko.
			log.Printf("Krowa %d wciąż ma mleko %d. Zostaje na dalsze dojenie.", u.ID, u.Udder)
			u.Command = cmdBMilking
		}
	} else {
		if u.Udder > 0 {
			// Ma mleko, ale nie może oddać → Czekaj w trybie "Obora"
			u.Command = cmdBMilking
			log.Printf("Krowa %d ma jeszcze mleko %d, ale nie ma miejsca na mleko %d", u.ID, u.Udder, bState.HumanPlayerState.Milk)
		} else {
			// Pusta → Pastwisko
			u.grazeCowPhase(pathfindingBudget, bState)
		}
	}
}

// electNewBarn przypisuje krowę do innej obory danego gracza o ile takowa istnieje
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
	x, y     int8
	cowSteps int8
}

type categorizedGrass struct {
	full1, full2, full3       []point
	grazed1, grazed2, grazed3 []point
	fallback                  []point
}

func findReachableGrassBFS(u *unit, bState *battleState, maxCowSteps int8) categorizedGrass {
	var collectedTiles categorizedGrass

	// Siatka 7x7 wokół krowy
	var cowCheckedTiles [7][7]bool
	cowCheckedTiles[3][3] = true // bieżące położenie krowy

	tilesToCheck := make([]tileSearchState, 0, 49)
	tilesToCheck = append(tilesToCheck, tileSearchState{x: int8(u.X), y: int8(u.Y), cowSteps: 0})

	for len(tilesToCheck) > 0 {
		currentTilePosition := tilesToCheck[0]
		tilesToCheck = tilesToCheck[1:]

		// jeśli zaszliśmy za daleko, to pomijamy
		if currentTilePosition.cowSteps >= maxCowSteps {
			continue
		}

		nextCowSteps := currentTilePosition.cowSteps + 1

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
				if !bState.Board.isValidWalkableTile(globalX, globalY) || bState.Board.Tiles[globalX][globalY].IsBurning {
					continue
				}

				candidatePoint := point{X: uint8(globalX), Y: uint8(globalY)}
				collectedTiles.fallback = append(collectedTiles.fallback, candidatePoint)

				// Podział kafelka według soczystości trawy
				electedTile := &bState.Board.Tiles[globalX][globalY]
				if isGrass(electedTile.TextureID) {
					if !electedTile.IsGrazed {
						switch nextCowSteps {
						case 1:
							collectedTiles.full1 = append(collectedTiles.full1, candidatePoint)
						case 2:
							collectedTiles.full2 = append(collectedTiles.full2, candidatePoint)
						case 3:
							collectedTiles.full3 = append(collectedTiles.full3, candidatePoint)
						}
					} else if uint16(electedTile.GrazedOverlayID) == spriteGrassGrazed {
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
				tilesToCheck = append(tilesToCheck, tileSearchState{x: globalX, y: globalY, cowSteps: nextCowSteps})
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

	log.Printf("Krowa otrzymała obrażenia, ucieka do obory na (%d,%d).", fleeCoords.X, fleeCoords.Y)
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
