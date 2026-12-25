package main

import (
	"fmt"
	"log"
	"math"
	"math/rand"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const (
	maxNoMoveTicks        = 100
	maxPathfindingBudget  = 40
	maxPathfindingRetries = 3
)

func (u *unit) executeAStarMovement(pathfindingBudget int, bState *battleState) {
	if !u.ensureValidPath(pathfindingBudget, bState) {
		return
	}

	u.moveAlongPath(bState.Board)
}

func (u *unit) ensureValidPath(pathfindingBudget int, bState *battleState) bool {
	if u.Command.isInteraction() {
		approachTile := &bState.Board.tiles[u.Approach.X][u.Approach.Y]

		if approachTile.unit != nil && approachTile.unit.ID != u.ID {
			newApproach, err := u.calculateApproachTile(u.Target, bState)
			if err == nil {
				u.Approach = newApproach
				u.invalidatePathForRecalculation()
			} else {
				u.setIdleWithReason("brak wolnego miejsca do podejścia")

				return false
			}
		}
	}

	if u.NoMoveTicks >= 15 && u.NoMoveTicks%15 == 0 {
		newApproach, err := u.calculateApproachTile(u.Target, bState)
		if err == nil {
			u.Approach = newApproach
			u.invalidatePathForRecalculation()
			u.NoMoveTicks = 0
			u.Delay = u.MaxDelay
		} else {
			x := int(u.Target.Position.X) + rand.Intn(6) - 3
			y := int(u.Target.Position.Y) + rand.Intn(6) - 3

			if bState.Board.isValidWalkableTile(int8(x), int8(y)) {
				u.Approach = point{X: uint8(x), Y: uint8(y)}
				u.invalidatePathForRecalculation()
				u.NoMoveTicks = 0
				u.Delay = u.MaxDelay
			}
		}
	}

	if u.hasValidPath(bState) {
		return true
	}

	if pathfindingBudget >= maxPathfindingBudget {
		u.waitForPathfindingBudget()

		return false
	}

	return u.calculateNewPath(bState.Board)
}

func (u *unit) calculateNewPath(board *boardData) bool {
	// 1. Jeśli jednostka nie ma u.Path to tworzymy
	// @reminder: 100 to liczba, która wydaje mi się wystarczająca po kilku próbach.
	//   Nie stoi za tym nic więcej niż kilka prób.
	if cap(u.Path) < 100 {
		fmt.Printf("calculateNewPath powiększa pojemność u.Path, bo 100 to zbyt mało. Potrzebowałem %v\n", cap(u.Path))
		u.Path = make([]point, 0, 100)
	}
	newPath := findPath(board, u, u.X, u.Y, u.Approach.X, u.Approach.Y, u.Path)

	if newPath == nil {
		u.handlePathfindingFailure()

		return false
	}

	u.setPathAndState(newPath)

	return true
}

func (u *unit) executeSuccessfulMove(x, y uint8, board *boardData) {
	u.executeMove(x, y, board)
	u.resetMovementCounters()
	u.Delay = u.MaxDelay
}

func (u *unit) waitForPathfindingBudget() {
	u.enterState(stateWaiting)
	u.Delay = uint16(3 + rng.Intn(5))
}

func (u *unit) setPathAndState(path []point) {
	u.setPath(path)
	u.enterState(u.determineActiveStateFromCommand())
	u.RetryAttempts = 0
}

func (u *unit) moveAlongPath(board *boardData) {
	if u.PathIndex >= len(u.Path) {
		u.clearPath()

		return
	}

	next := u.Path[u.PathIndex]

	if u.canMoveTo(next.X, next.Y, board) {
		u.executeSuccessfulMove(next.X, next.Y, board)
	} else {
		u.NoMoveTicks++
		u.enterState(stateWaiting)
		u.Delay = 1
	}
}

// Funkcje pomocnicze dla zarządzania ścieżką.
func (u *unit) setPath(path []point) {
	u.Path = path

	u.PathIndex = 1
}

func (u *unit) clearPath() {
	u.Path = u.Path[:0]
	u.PathIndex = 0
	u.NoMoveTicks = 0
	u.LastX, u.LastY = 0, 0
	u.Direction = rl.Vector2{X: 0, Y: 0}
}

func (u *unit) handlePathfindingFailure() {
	u.RetryAttempts++

	if u.RetryAttempts >= maxPathfindingRetries {
		u.setIdleWithReason("odnajdywanie drogi się wyłożyło na dobre")
		u.RetryAttempts = 0
	} else {
		u.enterState(stateWaiting)
		u.Delay = uint16(40 + rng.Intn(20))
		log.Printf("jednostka %d: odnajdywanie drogi zawiodło (podejście %d/%d)",
			u.ID, u.RetryAttempts, maxPathfindingRetries)
	}
}

func (u *unit) hasValidPath(bState *battleState) bool {
	if len(u.Path) == 0 || u.PathIndex >= len(u.Path) {
		return false
	}

	target, err := bState.resolveTarget(u.Target)
	if err != nil {
		return false
	}

	switch u.Target.Kind {
	case targetTile: // drzewa, puste pola
		return true
	case targetBuilding:
		return true
	case targetUnit:
		if target.unit != nil {
			return u.Target.Position.X == target.unit.X && u.Target.Position.Y == target.unit.Y
		}
	case targetNone:
		// nie wiem co to miałoby oznaczać
		return false
	default:
		// jeśli nie wiemy co, to przypał
		return false
	}

	return false
}

func (u *unit) invalidatePathForRecalculation() {
	u.Path = u.Path[:0]
	u.PathIndex = 0
}

func (u *unit) resetMovementCounters() {
	u.NoMoveTicks = 0
	u.LastX, u.LastY = u.X, u.Y
}

func (u *unit) canMoveTo(x, y uint8, board *boardData) bool {
	if x >= boardMaxX || y >= boardMaxY {
		return false
	}

	currentTile := &board.tiles[x][y]

	// Zderzenia z jednostkami
	if currentTile.unit != nil && currentTile.unit.ID != u.ID {
		return false
	}

	// Kolizja z terenem/budynkami.
	// Przekazujemy u, aby obsłużyć wyjątek krowy wchodzącej do obory.
	return isWalkableUnit(board, x, y, u)
}

// calculateMilkingSpot oblicza milking spot dla obory.
func (bld *building) calculateMilkingSpot() (uint8, uint8, bool) {
	if len(bld.OccupiedTiles) == 0 {
		return 0, 0, false
	}

	minX := uint8(math.MaxUint8)
	maxY := uint8(0)

	for _, occupiedTile := range bld.OccupiedTiles {
		if occupiedTile.X < minX {
			minX = occupiedTile.X
		}

		if occupiedTile.Y > maxY {
			maxY = occupiedTile.Y
		}
	}

	return minX, maxY, true
}

// executeMove wykonuje ruch na nową pozycję.
func (u *unit) executeMove(x, y uint8, board *boardData) {
	if board.tiles[u.X][u.Y].unit == u {
		board.tiles[u.X][u.Y].unit = nil
	}

	oldX, oldY := u.X, u.Y

	u.X, u.Y = x, y

	// Ustaw na nowej pozycji
	board.tiles[u.X][u.Y].unit = u

	u.PathIndex++
	u.updateMovementAnimation(oldX, oldY)
}

func (u *unit) isAtTarget() bool {
	return u.X == u.Approach.X && u.Y == u.Approach.Y
}

func (u *unit) move(pathfindingBudget int, bState *battleState) {
	if u.Command == cmdUAttack {
		if u.canAttackTargetFromCurrentPosition(bState) {
			if target, err := bState.resolveTarget(u.Target); err == nil {
				u.faceTarget(target)
			}

			// Nie wchodzimy w stateAttacking. Animację i obrażenia ustawia attack().
			return
		}

		// 25.04.2026 Dodaję bezpiecznik przerywający ruch jeśli cel przestał istnieć
		// Bez tego jednostka atakująca drzewo zaczyna się przemieszczać po jego upadku
		// szukając nowej pozycji do ataku nieistniejącego już celu.
		_, err := bState.resolveTarget(u.Target)
		if err != nil {
			u.setIdleWithReason("cel ataku przestał istnieć")

			return
		}
	}

	if u.isAtTarget() {
		u.handleTargetReached()

		return
	}

	// Jeśli utknęliśmy, to zarzucamy ruch
	if u.NoMoveTicks > maxNoMoveTicks {
		u.setIdleWithReason("przyblokowana")

		return
	}

	// Krótka przerwa po działaniach (atak, kradzież, czarowanie) blokuje rozpoczęcie ruchu.
	// Wyjątek: ucieczka z płonącego/nawiedzonego kafelka.
	currentTile := &bState.Board.tiles[u.X][u.Y]
	if !u.canMoveNow() && !currentTile.isBurning && !currentTile.ghostEffect {
		return
	}

	// Mag teleportuje się, gdy droga do celu zająłby więcej niż sześć kroków.

	if u.Type == unitMage && !currentTile.isBurning && !currentTile.ghostEffect &&
		u.Mana >= spellCostTeleport && !u.approachReachableOnFoot(bState.Board) {
		u.teleport(bState)

		return
	}

	u.executeAStarMovement(pathfindingBudget, bState)
}

func (u *unit) handleMovementTargetReached(bState *battleState) {
	if u.Command == cmdBMilking {
		return
	}
	// @todo: ogarnij, czy nie powinienem Target.position zastąpić u.Approach
	if u.State == stateMoving && u.X == u.Target.Position.X && u.Y == u.Target.Position.Y {
		u.handleTargetReached()
	}
}

// Obsługuje przemieszczanie się unitType == unitMage
// @todo: jeżeli mamy się teleportować to trzeba dać uruchomienie „atak”.
//         inaczej nie będzie widać, że cokolwiek rzucił.
func (u *unit) teleport(bState *battleState) {
	board := bState.Board

	// Rozkaz SI może wskazać pole poza planszą, a dalej indeksujemy Tiles
	// bez sprawdzania granic, więc odsiewamy to tutaj.
	if u.Approach.X >= boardMaxX || u.Approach.Y >= boardMaxY {
		u.setIdleWithReason("cel poza planszą")

		return
	}

	// Jeżeli chcemy tylko iść, ale pole zajęte, to szukamy czegoś obok
	if u.Command == cmdUMove && !u.approachIsSafe(board) {
		coords, _ := findTileForAttacking(u, nil, nil, &u.Approach, board)

		if newApproachTile, ok := getClosestOccupiedTile(&u.Approach, &coords); ok {
			u.Approach = *newApproachTile
		}
	}

	// Jeżeli nowe pole zawiodło, to czekamy
	if !u.approachIsSafe(board) {
		u.NoMoveTicks++
		u.enterState(stateWaiting)
		u.Delay = 1

		return
	}

	if !u.tryToDecreaseMana(spellCostTeleport) {
		return
	}

	u.facePoint(u.Approach)

	// usuwamy z planszy samego siebie
	if board.tiles[u.X][u.Y].unit == u {
		board.tiles[u.X][u.Y].unit = nil
	}
	// zmieniamy położenie na docelowe
	u.X = u.Approach.X
	u.Y = u.Approach.Y

	// wstawiamy się w docelowe miejsce
	board.tiles[u.X][u.Y].unit = u

	// Ponieważ ruch mógł się nie udać, po udanym zakończeniu czyścimy
	// liczniki związane z czekaniem i chodzeniem
	u.resetMovementCounters()
	// @reminder: @todo: z jakiegoś powodu mogę natychmiast prześć z ataku do teleportu
	// u.Delay = u.MaxDelay ↓↓↓ ustawia własne delay więc ta linijka bez sensu
	u.setActionTimings(actTeleport)
}

// Sprawdza, czy mag może pojawić się na Approach:
// wolne, przechodnie, niepłonące, nienawiedzone.
func (u *unit) approachIsSafe(board *boardData) bool {
	if !u.canMoveTo(u.Approach.X, u.Approach.Y, board) {
		return false
	}

	currentApproachTile := &board.tiles[u.Approach.X][u.Approach.Y]

	return !currentApproachTile.isBurning && !currentApproachTile.ghostEffect
}

// Próg kroków marszu: powyżej niego mag się teleportuje, poniżej idzie pieszo.
const teleportWalkThreshold = 6

// Sprawdza za pomocą BFS, czy mag może przejść się do celu zamiast teleportować.
// Do sześciu kroków (teleportWalkThreshold) musi iść z buta. Powyżej może czarować.
func (u *unit) approachReachableOnFoot(board *boardData) bool {
	var mageCheckedTiles [13][13]bool
	mageCheckedTiles[6][6] = true // bieżące położenie maga

	tilesToCheck := make([]tileSearchState, 0, 169)
	tilesToCheck = append(tilesToCheck, tileSearchState{x: int8(u.X), y: int8(u.Y), steps: 0})

	for len(tilesToCheck) > 0 {
		currentTilePosition := tilesToCheck[0]
		tilesToCheck = tilesToCheck[1:]

		// Dotarliśmy do celu pieszo, więc teleport nie jest potrzebny
		if currentTilePosition.x == int8(u.Approach.X) && currentTilePosition.y == int8(u.Approach.Y) {
			return true
		}

		// jeśli zaszliśmy za daleko, to pomijamy
		if currentTilePosition.steps >= teleportWalkThreshold {
			continue
		}

		nextSteps := currentTilePosition.steps + 1

		for columnStep := int8(-1); columnStep <= 1; columnStep++ {
			for rowStep := int8(-1); rowStep <= 1; rowStep++ {
				// jeśli jesteśmy na miejscu szukającego maga, to pomijamy
				if rowStep == 0 && columnStep == 0 {
					continue
				}

				// Współrzędne kafelka na planszy; bezwzględna współrzędna
				globalX := currentTilePosition.x + rowStep
				globalY := currentTilePosition.y + columnStep

				// Współrzędna względem maga; pilnuje, czy wychodzimy poza kwadrat 13na13
				localX := globalX - int8(u.X) + 6
				localY := globalY - int8(u.Y) + 6

				// Ograniczenie aby nie wyjść poza przeszukiwany obszar
				if localX < 0 || localX >= 13 || localY < 0 || localY >= 13 {
					continue
				}

				// Już odwiedzone kafelki pomijamy
				if mageCheckedTiles[localX][localY] {
					continue
				}

				// Oznaczamy kafelek jako odwiedzony
				mageCheckedTiles[localX][localY] = true

				// Sprawdzenie, czy można na nim stanąć. Mag omija ogień i duchy
				// @reminder: krowa nie pomija duchów, bo „nie rozumie” czarów.
				if !board.isValidWalkableTile(globalX, globalY) ||
					board.tiles[globalX][globalY].isBurning ||
					board.tiles[globalX][globalY].ghostEffect {

					continue
				}

				// Dodajemy wyłącznie kafelki przechodnie i mieszczące się w planszy
				tilesToCheck = append(tilesToCheck, tileSearchState{x: globalX, y: globalY, steps: nextSteps})
			}
		}
	}

	return false
}
