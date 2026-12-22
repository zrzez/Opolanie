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
	// 1. Ucieczka
	if u.Command == cmdUFlee {
		if u.isAtTarget() {
			u.setIdle()
		} else {
			u.move(pathfindingBudget, bState)
		}
		return
	}

	// 2. Tryb: „Stać bezmyślnie”, rozkaz od gracza
	// @todo: muszę to wypróbować i zobaczyć, jak to wyłączyć, krowa nie może w nieskończoność stać bezczynnie
	// @reminder: w tej chwili cmdUStop powoduje przejście w bezczynność, jest to inne zachowanie niż w
	// pierwowzorze ponieważ tam naciśnięcie tarczy oznaczało „utrzymanie pozycji”.
	if u.Command == cmdUStop {
		// @reminder: jedyne użycie idleCow. Pewnie do zastąpienia zwykłym idle
		u.idleCow() //- @reminder: krowy z cmdUStop w tej postaci przechodzą płynnie do wypasu.
		// nie jest to pożądane zachowanie. Później do tego wrócę - 13.12.2026

		return
	}

	switch u.State {
	case stateMoving:
		u.handleCowMoving(pathfindingBudget, bState)

	case stateGrazing:
		// Skończyło się czekanie. Próbujemy coś zjeść
		if u.tryEatGrass(bState) {
			u.Delay = eatingDelay

			return
		}
		// Nie ma co jeść, czas pomyśleć
		u.evaluateCowDecision(bState)

	case stateWaitingForMilking, stateWaiting:
		u.handleCowWaiting(bState)

	case stateMilking:
		u.handleCowMilking(bState)

	case stateIdle:
		if u.Command == cmdUIdle {
			return
		}

		// ↓↓↓↓ Świeżo stworzona krowa nie ma nic do roboty.
		u.evaluateCowDecision(bState)

	default:
		// Coś poszło źle. Próbujemy się ogarnąć.
		fmt.Printf("KROWA %d: nieoczekiwany stan %d, próba podjęcia decyzji\n", u.ID, u.State)

		u.evaluateCowDecision(bState)
	}
}

func (u *unit) handleCowMoving(pathfindingBudget int, bState *battleState) {
	// 1. Sprawdzamy, czy krowa jest na miejscu
	if u.isAtTarget() {
		currentTile := &bState.Board.tiles[u.X][u.Y]

		// A: Dotarliśmy na miejsce wypasania
		if u.Command == cmdUGraze && isGrass(currentTile.textureID) {
			u.State = stateGrazing
			u.setAnimationType()

			// Żreć, żreć
			if u.tryEatGrass(bState) {
				u.Delay = eatingDelay
			} else {
				u.evaluateCowDecision(bState)
			}

			return
		}

		// B: Jesteśmy w oborze
		if u.Command == cmdBMilking && u.BelongsTo != nil {
			milkingSpot := u.BelongsTo.OccupiedTiles[2]
			if u.X == milkingSpot.X && u.Y == milkingSpot.Y {
				// Udało się wejść, w mordę jeża
				u.State = stateMilking
				u.setAnimationType()
				u.clearPath()
				u.Delay = u.MaxDelay

				return
			}
			// Dotarła, ale obora jest zajęta
			u.State = stateWaitingForMilking
			u.setAnimationType()
			u.clearPath()
			u.Delay = 0

			return
		}

		// C: Idziemy sobie gdzieś indziej
		u.clearPath()
		u.evaluateCowDecision(bState)

		return
	}

	// 2. Nie dotarliśmy jeszcze do celu
	u.move(pathfindingBudget, bState)
}

// Obsługuje czekanie na wolenienie się miejsca dojenia oraz czekanie na odblokowanie drogi.
func (u *unit) handleCowWaiting(bState *battleState) {
	// Czekamy na zwolnienie się miejsca w publiczno-prywatnej oborze
	if u.State == stateWaitingForMilking && u.BelongsTo != nil {
		milkingSpot := u.BelongsTo.OccupiedTiles[2]
		spotTile := &bState.Board.tiles[milkingSpot.X][milkingSpot.Y]
		isSpotFree := spotTile.unit == nil || spotTile.unit.ID == u.ID

		if isSpotFree {
			// Zwolniło się! Idziem!
			// Boczkowi się zawsze chce w tym samym czasie
			u.State = stateMoving
			u.setAnimationType()

			u.Approach = milkingSpot
			u.Target = targetReference{Kind: targetTile, Position: milkingSpot}

			u.invalidatePathForRecalculation()

			return
		}
		// Miejsce zajęte. Czekamy i grzecznie patrzymy na oborę
		u.facePoint(milkingSpot)

		return
	}

	u.State = stateMoving
	u.setAnimationType()
}

func (u *unit) handleCowMilking(bState *battleState) {
	u.Command = cmdBMilking

	// Przelej mleko
	u.performMilkingAction(bState)

	// Jeśli wymiona puste → wybierz co dalej
	if u.Udder == 0 {
		u.evaluateCowDecision(bState)

		return
	}

	// Wymiona wciąż pełne
	u.Delay = u.MaxDelay
}

// Decyduje co robić
func (u *unit) evaluateCowDecision(bState *battleState) {
	// 1. Upewniamy się, że krowa ma oborę
	if u.BelongsTo == nil || !u.BelongsTo.Exists {
		u.electNewBarn(bState)

		// @reminder: co jeżeli krowa jednak nie ma obory?
		// Teraz wchodzimy w drugiego ifa i dajemy setIdleWithReason.
		// Może trzeba jednak inaczej to rozegrać?
	}

	// 2. Pełne wymiona - idziemy do obory
	if u.Udder >= fullUdderAmount {
		if u.BelongsTo != nil {
			approachTile := u.findBestMilkingApproach(bState)

			u.Command = cmdBMilking
			u.Target = targetReference{Kind: targetTile, Position: approachTile}
			u.Approach = approachTile
			u.State = stateMoving

			u.setAnimationType()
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
		log.Printf("unit %d (KROWA): Znalazłam trawę.", u.ID)

		u.Command = cmdUGraze
		u.Target = targetReference{Kind: targetTile, Position: grassTile}
		u.Approach = grassTile
		u.State = stateMoving

		u.setAnimationType()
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
			tempPath := findPath(bState.Board, u, u.X, u.Y, coord.X, coord.Y, u.Path)
			if tempPath != nil && len(tempPath) < minPathLen {
				minPathLen = len(tempPath)
				bestX, bestY = coord.X, coord.Y
				found = true
			}
		}
	}

	if found {
		log.Printf("unit %d (COW): Wracam pod oborę (brak paszy).", u.ID)

		u.Command = cmdUMove
		u.Target = targetReference{Kind: targetTile, Position: point{X: bestX, Y: bestY}}
		u.Approach = point{X: bestX, Y: bestY}
		u.State = stateMoving

		u.setAnimationType()
		u.invalidatePathForRecalculation()
	} else {
		u.setIdleWithReason("brak trawy i brak miejsca przy oborze")
	}
}

// Krowa stoi i nic nie robi.
func (u *unit) idleCow() {
	if u.State != stateIdle {
		u.setIdle()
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

// @todo: @reminder: wydaje mi się, że krowy zbyt szybko wytwarzają mleko - 13.12.2026
const (
	milkGainHealthyGrass = 25
	milkGainGrazedGrass  = 13
)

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
		fmt.Println("tryEatGrass(), przełącznik, przypadek domyślny zwraca false")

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
	// @reminder: Jedynie do logowania, może zostać usunięte później.
	milkBefore := bState.HumanPlayerState.Milk
	ownerState := bState.getPlayerState(u.Owner)

	transferredMilk := u.performMilking(ownerState)

	// @reminder: Później można wywalić wraz z var milkBefore.
	u.logMilkingResult(transferredMilk, milkBefore, bState)

	return transferredMilk
}

// Służy jedynie do logowania, może zostać później usunięte.
func (u *unit) logMilkingResult(transferred, milkBefore uint16, bState *battleState) {
	playerState := bState.HumanPlayerState

	switch {
	case transferred > 0 && u.Udder <= 0:
		log.Printf("Krowa %d: wydojona (%d/%d), idzie się paść. Mleko: %d → %d/%d",
			u.ID, u.Udder, fullUdderAmount, milkBefore, playerState.Milk, playerState.MaxMilk)
	case transferred > 0:
		log.Printf("Krowa %d: oddaje mleko (%d/%d), pozostaje w oborze. Mleko: %d → %d/%d",
			u.ID, u.Udder, fullUdderAmount, milkBefore, playerState.Milk, playerState.MaxMilk)
	case u.Udder > 0:
		log.Printf("Krowa %d: ma mleko (%d), ale brak miejsca (%d/%d). Stoi beczynnie.",
			u.ID, u.Udder, playerState.Milk, playerState.MaxMilk)
	}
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
				if !bState.Board.isValidWalkableTile(globalX, globalY) || bState.Board.tiles[globalX][globalY].isBurning {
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
