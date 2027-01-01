package main

import (
	"fmt"
	"math"
)

const palisadeStrategicBuildingProximity = 10

// ============
// Próba rozplątania units.go, tutaj powinny trafiać funkcje związane z
// przetwarzaniem rozkazów przez jednoski.

func (u *unit) addUnitCommand(cmd *command, bState *battleState) {
	if cmd == nil {
		return
	}

	switch cmd.ActionType {
	case cmdUAttack:
		target, err := bState.resolveTarget(cmd.Target)
		if err != nil || !u.canAttack(target) {
			return
		}

	case cmdUStealCow:
		if u.Type != unitShepherd {
			return
		}
	}

	u.CurrentSpell = cmd.Spell
	u.AllowFriendlyFire = cmd.FriendlyFire

	var approach point
	if cmd.ActionType.isInteraction() {
		var err error
		approach, err = u.calculateApproachTile(cmd.Target, bState)
		if err != nil {
			u.setIdleWithReason("cel nieosiągalny")
			return
		}
	} else {
		approach = cmd.Target.Position
	}

	u.prepareForNewCommand(cmd.ActionType, cmd.Target, approach)
	u.applyCommandState(cmd.ActionType)
}

func (u *unit) setIdleWithReason(reason string) {
	fmt.Println(reason)

	u.enterState(stateIdle)
	u.Command = cmdUIdle
	u.clearPath()
	u.AllowFriendlyFire = false

	// Dodaję czyszczenie celu, bo powoduje niespójność w stanie
	// bez tego jednostka jednocześnie jest bezczynna, jak i ma cel do ataku!
	u.Target = targetReference{}
	u.Approach = point{}
}

// @reminder: @todo: ustawianie rodzaju uruchomienia w tym miejscu nie jest
// najlepszym pomysłem. Przez to muszę polować na u.AnimationType w różnych
// miejscach zamiast mieć jedno łatwe w utrzymaniu skupisko.
// @todo: muszę sobie przypomnieć i zapisać czemu mam w ogóle command.isInteraction.
//         kompletnie zapomniałem co to robi i, czy muszę „to utrzymywać” dodając nowe
//         rozkazy.
func (u *unit) applyCommandState(command commandType) {
	// Rozkaz interakcji nie wchodzi od razu w stan akcji: to, czy jednostka może
	// zaatakować/pracować, rozstrzyga „handler” rozkazu po sprawdzeniu zasięgu
	// i gotowości (canActNow). Inaczej animacja ataku rozpoczęłąby się przy samym rozkazie.
	if command.isInteraction() {
		u.enterState(stateMoving)

		return
	}

	switch command {
	case cmdUMove, cmdUFlee:
		u.enterState(stateMoving)
	case cmdUStop:
		u.enterState(stateIdle)
		u.Command = cmdUIdle
	default:
		u.setIdleWithReason("nieobsługiwany rozkaz w applyCommandState")
	}
}

func (u *unit) executeCommandAction(pathfindingBudget int, bState *battleState) {
	switch u.Command {
	case cmdUMove, cmdUFlee:
		u.move(pathfindingBudget, bState)

	case cmdUAttack:
		u.handleAttackCommand(pathfindingBudget, bState)

	case cmdUBuild, cmdURepair:
		u.handleWorkCommand(pathfindingBudget, bState)

	case cmdUCastSpell:
		u.castSpell(pathfindingBudget, bState)

	case cmdUStealCow:
		u.handleStealCowCommadn(pathfindingBudget, bState)

	case cmdUGraze:
		u.handleGrazeCommand(pathfindingBudget, bState)

	case cmdUMilking:
		u.handleMilkingCommand(pathfindingBudget, bState)

	case cmdUIdle, cmdUStop:
		u.actOnIdle(bState)

	default:
		u.setIdleWithReason("nieobsługiwany rozkaz w executeCommandAction")
	}
}

func (u *unit) handleAttackCommand(pathfindingBudget int, bState *battleState) {
	if u.canAttackTargetFromCurrentPosition(bState) {
		if target, err := bState.resolveTarget(u.Target); err == nil {
			u.faceTarget(target)
		}

		// Stan ataku ustawia dopiero attack() po udanym uderzeniu.
		// enterState(stateAttacking) tutaj ładowałoby Delay=MaxDelay i grało „atak
		// widmo”, nadpisywane chwilę później prawdziwym atakiem.
		if u.canActNow() {
			u.attack(bState)
		}

	} else {
		u.enterState(stateMoving)

		if approach, err := u.findApproachTileForTarget(u.Target, bState); err == nil {
			u.Approach = approach
			u.invalidatePathForRecalculation()
		}

		u.move(pathfindingBudget, bState)
	}
}

func (u *unit) handleStealCowCommadn(pathfindingBudget int, bState *battleState) {
	if u.canAttackTargetFromCurrentPosition(bState) {
		if target, err := bState.resolveTarget(u.Target); err == nil {
			u.faceTarget(target)
		}

		// Stan kradzieży ustawia dopiero stealCow() po udanej kradzieży.
		if u.canActNow() {
			u.stealCow(bState)
		}

	} else {
		u.enterState(stateMoving)

		if approach, err := u.findApproachTileForTarget(u.Target, bState); err == nil {
			u.Approach = approach
			u.invalidatePathForRecalculation()
		}

		u.move(pathfindingBudget, bState)
	}
}

func (u *unit) handleWorkCommand(pathfindingBudget int, bState *battleState) {
	// 1. Cel musi istnieć.
	target, err := bState.resolveTarget(u.Target)
	if err != nil || target.building == nil {
		u.setIdleWithReason("cel prac zniknął lub nie jest budynkiem")
		return
	}

	// 2. Poza zasięgiem idziemy.
	if !u.canAttackTargetFromCurrentPosition(bState) {
		u.enterState(stateMoving)
		u.move(pathfindingBudget, bState)
		return
	}

	u.faceTarget(target)

	if !u.canActNow() {
		return
	}

	// 3. Porcja pracy.
	var amount uint16

	switch u.Owner {
	case bState.HumanPlayerState.PlayerID:
		amount = repairAmountPlayer
	case bState.AIEnemyState.PlayerID:
		amount = repairAmountAI
	}

	// 4. Stan i animację ustawiamy dopiero po wykonaniu pracy (jak attack() po ok).
	// enterState przed pracą ładowałoby Delay=MaxDelay i grało „pracę widmo”
	// nadpisywaną dopiero recoil po właściwej pracy.
	if u.Command == cmdUBuild {
		if !target.building.build(amount) {
			u.setIdleWithReason("budowa ukończona")
			return
		}

		u.enterState(stateBuilding)
		u.setActionTimings(actBuild)
	} else {
		if !target.building.repair(amount) {
			u.setIdleWithReason("naprawa ukończona")
			return
		}

		u.enterState(stateRepairing)
		u.setActionTimings(actRepair)
	}
}

func (u *unit) canAttackTargetFromCurrentPosition(bState *battleState) bool {
	currentTile := &bState.Board.tiles[u.X][u.Y]
	if currentTile.isBurning || currentTile.ghostEffect {
		u.invalidatePathForRecalculation()

		newApproach, err := u.calculateApproachTile(u.Target, bState)
		if err == nil {
			u.Approach = newApproach
		}

		return false
	}

	target, err := bState.resolveTarget(u.Target)
	if err != nil {
		return false
	}

	return u.canInteractFromCurrentTile(target, bState.Board)
}

// Rozstrzyga, czy jednostka może oddziaływać na cel z bieżącego kafelka.
// Musi być bezpieczny, bo woła go też dobór podejścia: jednostka stojąca
// w zasięgu nie potrzebuje wolnego kafelka obok celu,
// jej bieżąca pozycja jest prawidłowym podejściem.
func (u *unit) canInteractFromCurrentTile(target *combatTarget, board *boardData) bool {
	currentTile := &board.tiles[u.X][u.Y]
	if currentTile.isBurning || currentTile.ghostEffect {
		return false
	}

	// @reminder: dzięki temu sprawdzeniu jednostki idące ściąć drzewo nie ładują się w
	//   miejsce, na które zaraz spadnie. Bez tego ignorowałyby bezpieczne podejście.
	if u.Type == unitAxeman && target.tile != nil && target.tile.isTree() {
		if u.X == target.tile.x-1 && u.Y == target.tile.y {
			return false
		}
	}

	return u.calculateDistanceToTarget(target) <= u.AttackRange
}

// @reminder: o ile kojarzę to tutaj korzystam ze złego sposobu obliczania odległości.
//    Powinna być odległość Czebyszewa.
func (u *unit) calculateDistanceToTarget(target *combatTarget) uint8 {
	if target.unit != nil {
		return uint8(math.Max(
			math.Abs(float64(int(u.X)-int(target.unit.X))),
			math.Abs(float64(int(u.Y)-int(target.unit.Y))),
		))
	}

	if target.building != nil {
		return getDistanceToUnit(target.building.Type, target.building.OccupiedTiles[0], u.X, u.Y)
	}

	// Atak na drzewo
	return uint8(math.Max(
		math.Abs(float64(int(u.X)-int(target.tile.x))),
		math.Abs(float64(int(u.Y)-int(target.tile.y))),
	))
}

func (u *unit) calculateApproachTile(targetRef targetReference, bState *battleState) (point, error) {
	// Krowa staje NA trawie a nie obok. Ma swoje „podejście”.
	switch u.Command {
	case cmdUGraze:
		return targetRef.Position, nil
	case cmdUMilking:
		return u.findBestMilkingApproach(bState), nil
	}

	if u.CurrentSpell != spellNone {
		if target, err := bState.resolveTarget(targetRef); err == nil &&
			u.canInteractFromCurrentTile(target, bState.Board) {
			return point{X: u.X, Y: u.Y}, nil
		}

		approachTile, err := u.findApproachTileForSpell(targetRef.Position, bState)
		if err != nil {
			return point{}, err
		}

		return approachTile, nil
	}

	// Budynki, jednostki i drzewa jako cel
	return u.findApproachTileForTarget(targetRef, bState)
}

func (u *unit) findApproachTileForSpell(targetPosition point, bState *battleState) (point, error) {
	switch u.CurrentSpell {
	case spellMagicShower:

		validCoords, ok := findTileForAttacking(u, nil, nil, &targetPosition, bState.Board)
		if !ok {
			return point{}, fmt.Errorf("nie ma podejścia do celu")
		}

		return findBestReachableTile(u, validCoords, bState)

	// ↓↓↓↓↓ Poniższe przypadki nie muszą korzystać z A*
	case spellMagicShield, spellMagicSight:
		// Czary, które przyjmują rzucającego jako swój cel.
		return point{X: u.X, Y: u.Y}, nil
	case spellNone:
		// To nigdy nie powinno mieć miejsca, bo warunkiem wywołania
		// jest u.CurrentSpell != spellNone.
		return point{X: u.X, Y: u.Y}, fmt.Errorf("próba rzucenia spellNone")
	default:
		// To nigdy nie powinno mieć miejsca, bo wszystkie czary są obsłużone
		return point{X: u.X, Y: u.Y}, fmt.Errorf("nieznany rodzaj czaru")
	}
}

func (u *unit) findApproachTileForTarget(targetRef targetReference, bState *battleState) (point, error) {
	target, err := bState.resolveTarget(targetRef)
	if err != nil {
		return point{}, err
	}

	// Jednostka mająca cel w zasięgu nie potrzebuje wolnego kafelka
	// obok niego — bieżąca pozycja jest prawidłowym podejściem. Bez tego
	// cel otoczony jednostkami lub na skraju planszy był nieosiągalny.
	if u.canInteractFromCurrentTile(target, bState.Board) {
		return point{X: u.X, Y: u.Y}, nil
	}

	var targetU *unit

	var targetBld *building

	var targetTree *point

	switch {
	case target.building != nil && (target.building.Exists || target.building.Type == buildingBridge):
		targetBld = target.building
	case target.unit.isAlive():
		targetU = target.unit
	case target.tile != nil: //&& target.Tile.isTree():
		targetTree = &targetRef.Position
	}

	validCoords, ok := findTileForAttacking(u, targetU, targetBld, targetTree, bState.Board)
	if !ok {
		return point{}, fmt.Errorf("nie ma podejścia do celu: %t", ok)
	}

	return findBestReachableTile(u, validCoords, bState)
}

// Sprawdza, czy jednostka może zaatakować wybrany cel.
func (u *unit) canAttack(target *combatTarget) bool {
	if u.Type.isHarmless() {
		return false
	}

	switch {
	case target.unit != nil:
		// Nie możemy okaleczyć samego siebie
		return target.unit.Exists && target.unit.ID != u.ID

	case target.building != nil:
		return canAttackBuilding(u.Type, target.building)

	case target.tile != nil:
		// Pole z drzewem, sprawdzamy, czy możemy je niszczyć
		return target.tile.isTree() && u.canDamageTree(target.tile)

	default:
		// Wydaje się, że cel nie istnieje
		return false
	}
}

// Sprawdza, czy jednostka może zaatakować wybrany budynek.
func canAttackBuilding(attackerType unitType, targetBuilding *building) bool {
	switch {
	case !targetBuilding.Exists:
		// @reminder: ten przypadek obsługuje ukończone mosty.
		return false

	case attackerType == unitMage || attackerType.isHarmless():
		return false

	case targetBuilding.Type == buildingPalisade && !attackerType.canDamagePalisades():
		return false

	default:
		return true
	}
}

func (u *unit) validateAttackTarget(target *combatTarget) error {
	// Bezpiecznik: executeActionByDistance ustawia cmdUAttack z pominięciem addUnitCommand.
	if !u.canAttack(target) {
		return fmt.Errorf("ten typ jednostki nie może zaatakować tego celu")
	}

	isFriendly := (target.unit != nil && target.unit.Owner == u.Owner) ||
		(target.building != nil && target.building.Owner == u.Owner)

	if isFriendly && !u.AllowFriendlyFire {
		return fmt.Errorf("atak na jednostkę sojuszniczą niedozwolony")
	}

	if target.building != nil {
		if target.building.Type == buildingPalisade && !u.Type.canDamagePalisades() {
			return fmt.Errorf("jednostka nie może niszczyć palisad")
		}

		if target.building.HP == 0 {
			return fmt.Errorf("budynek zburzony")
		}
	}

	if target.unit != nil && target.unit.HP == 0 {
		return fmt.Errorf("cel już ubity")
	}

	if target.tile != nil && !target.tile.isStandingTree() {
		return fmt.Errorf("drzewo zostało już ścięte")
	}

	return nil
}

func (u *unit) canAttackTarget(target *combatTarget) bool {
	distance := u.calculateDistanceToTarget(target)

	return distance <= u.AttackRange
}

// !
func (u *unit) getRangedTargetCoords(target *combatTarget) (*point, bool) {
	switch {
	case target.unit != nil:
		return &point{X: target.unit.X, Y: target.unit.Y}, true
	case target.building != nil:
		return getClosestOccupiedTile(&point{X: u.X, Y: u.Y}, &target.building.OccupiedTiles)
	case target.tile != nil: // drzewa dla unitPriest
		return &point{X: target.tile.x, Y: target.tile.y}, true

	}

	return nil, false
}

func (u *unit) handleTargetPostAttack(target *combatTarget) {
	// Sprawdź czy cel przestał istnieć LUB ma 0 HP
	var targetDestroyed bool

	if target.unit != nil && (!target.unit.Exists || target.unit.HP == 0) {
		targetDestroyed = true
	}

	if target.building != nil {
		if target.building.Type == buildingBridge {
			targetDestroyed = false
		} else if !target.building.Exists || target.building.HP == 0 {
			targetDestroyed = true
		}
	}

	if targetDestroyed {
		u.setIdleWithReason("cel zniszczony")
	} else {
		u.enterState(stateAttacking)
		u.AnimationFrame = 0
	}
}

// @todo: o ile pamiętam, to jest do poprawy
func (u *unit) findNearestPalisade(bState *battleState, radius uint8,
) *building {
	var best *building
	minD := math.MaxFloat64

	for _, pal := range bState.Buildings {
		if pal.isAlive() || pal.Type != buildingPalisade {
			continue
		}

		cx, cy, _ := pal.getCenter()
		dx := math.Abs(float64(u.X - cx))
		dy := math.Abs(float64(u.Y - cy))
		d := math.Max(dx, dy)

		if d <= float64(radius) && d < minD {
			if u.isImportantPalisade(pal, bState) {
				minD = d
				best = pal
			}
		}
	}

	return best
}

func (u *unit) isImportantPalisade(palisade *building, bState *battleState) bool {
	if u.Owner != bState.AIPlayerID || !u.Type.canDamagePalisades() {
		return false
	}

	if !palisade.isAlive() || palisade.Type != buildingPalisade {
		return false
	}

	palCenterX, palCenterY, _ := palisade.getCenter()

	for _, bld := range bState.Buildings {
		if !bld.isAlive() || bld.Owner == u.Owner || bld.Type == buildingPalisade || bld.ID == palisade.ID {
			continue
		}

		bldCenterX, bldCenterY, bldHasCenter := bld.getCenter()

		if !bldHasCenter {
			continue
		}

		distToPalisadeCenter := math.Max(math.Abs(float64(palCenterX-bldCenterX)), math.Abs(float64(palCenterY-bldCenterY)))
		if distToPalisadeCenter > float64(palisadeStrategicBuildingProximity) {
			continue
		}

		bldHasCenter = bState.Board.hasSpaceAroundBuilding(bld)

		if !bldHasCenter {
			return true
		}
	}

	return false
}

func (u *unit) handleTargetSearch(bState *battleState) {
	if u.Owner == bState.HumanPlayerState.PlayerID {
		u.handleTargetSearchForHumanPlayer(bState)
	} else {
		u.handleTargetSearchForAI(bState)
	}
}

// @reminder: szukanie celu dla gracza i SI różnią się szczegółami, np. jednostka gracza nie napadają
//    samoistnie na wrogie budynki.
func (u *unit) handleTargetSearchForHumanPlayer(bState *battleState) {
	primaryTargetUnit, _, foundPrimary := findNearestEnemyExtended(u, bState)

	if !foundPrimary {
		u.setIdle()

		return
	}

	if primaryTargetUnit != nil && primaryTargetUnit.Exists {
		u.handleUnitTarget(primaryTargetUnit, bState)

		return
	}

	u.setIdle()
}

// @reminder: szukanie celu dla gracza i SI różnią się szczegółami, np. jednostka gracza nie napadają
//    samoistnie na wrogie budynki
// @reminder: @todo: Muszę później dodać ograniczenia co do znajomości planszy przez SI. bState cośtam NOŁLEDŻ
func (u *unit) handleTargetSearchForAI(bState *battleState) {
	isPalisadeBreaker := u.Type.canDamagePalisades()

	primaryTargetUnit, primaryTargetBuilding, foundPrimary := findNearestEnemyExtended(u, bState)

	if isPalisadeBreaker && foundPrimary && primaryTargetBuilding.isAlive() {
		ok := bState.Board.hasSpaceAroundBuilding(primaryTargetBuilding)

		if !ok {
			palisadeTarget := u.findNearestPalisade(bState, u.SightRange)

			if palisadeTarget != nil {
				u.handleBuildingTarget(palisadeTarget, bState)

				return
			}
		}
	}

	if !foundPrimary {
		u.setIdle()

		return
	}

	if primaryTargetUnit != nil {
		u.handleUnitTarget(primaryTargetUnit, bState)
	}

	if primaryTargetBuilding != nil {
		u.handleBuildingTarget(primaryTargetBuilding, bState)
	}
}

func (u *unit) executeActionByDistance(distance uint8) {
	if distance > u.SightRange {
		u.setIdleWithReason("cel poza zasięgiem widzenia")

		return
	}

	u.Command = cmdUAttack

	// Stan ataku zatwierdzi handleAttackCommand po sprawdzeniu zasięgu i gotowości;
	// nie wchodzimy w animację walki w momencie zdobycia celu.
	u.enterState(stateMoving)
	u.invalidatePathForRecalculation()
	u.facePoint(u.Approach)
}

func (u *unit) executeActionBasedOnDistance(bState *battleState) {
	target, err := bState.resolveTarget(u.Target)
	if err != nil {
		u.setIdleWithReason("cel przestał istnieć lub jest nieosiągalny")

		return
	}

	// @reminder: @todo: tutaj trzeba dodać podobną obsługę dla SI
	if u.Owner == bState.HumanPlayerState.PlayerID {
		if targetCoords, ok := u.getRangedTargetCoords(target); ok &&
			bState.HumanPlayerState.knowledge.stateAt(*targetCoords) != visibilityVisible {
			u.setIdleWithReason("cel poza zasięgiem widzenia gracza")

			return
		}
	}

	distance := u.calculateDistanceToTarget(target)
	u.executeActionByDistance(distance)
}

func (u *unit) actOnIdle(bState *battleState) {
	if u.Type == unitCow {
		u.evaluateCowDecision(bState)

		return
	}

	if !u.canActOnIdle() {
		return
	}

	if !u.isReadyToAct(bState) {
		return
	}

	currentTile := &bState.Board.tiles[u.X][u.Y]
	if currentTile.isBurning || currentTile.ghostEffect {
		u.fleeBurningTile(bState)

		return
	}

	u.handleTargetSearch(bState)
}

func (u *unit) fleeBurningTile(bState *battleState) {
	var safeTiles []point

	for dy := -5; dy <= 4; dy++ {
		for dx := -5; dx <= 4; dx++ {
			// obecne miejsce nie jest brane pod uwagę
			if dx == 0 && dy == 0 {
				continue
			}

			checkX, checkY := int(u.X)+dx, int(u.Y)+dy

			// współrzędne muszą się mieścić w planszy
			if checkX < 0 || checkX >= int(boardMaxX) || checkY < 0 || checkY >= int(boardMaxY) {
				continue
			}

			electedTile := &bState.Board.tiles[checkX][checkY]

			if !electedTile.isBurning && !electedTile.ghostEffect && electedTile.unit == nil &&
				isWalkableUnit(bState.Board, uint8(checkX), uint8(checkY), u) {
				safeTiles = append(safeTiles, point{X: uint8(checkX), Y: uint8(checkY)})
			}
		}
	}

	if len(safeTiles) == 0 {
		return
	}

	target, err := findBestReachableTile(u, safeTiles, bState)

	if err != nil {
		return
	}

	u.Command = cmdUMove
	u.Approach = target
	u.enterState(stateMoving)
	u.invalidatePathForRecalculation()
	// @todo: @reminder: do sprawdzenia, czy opóźnienie właściwe
	u.Delay = 1
	u.facePoint(target)
}

func (u *unit) canActOnIdle() bool {
	return u.Type != unitCow && u.Type != unitShepherd
}

func (u *unit) isReadyToAct(bState *battleState) bool {
	// 1. Siedzi i nie robi nic
	if u.State == stateIdle && u.Command == cmdUIdle {
		return true
	}

	// 2. Próbuje atakować
	if u.Command == cmdUAttack {
		// Więc sprawdzamy, czy cel jeszcze istnieje
		_, err := bState.resolveTarget(u.Target)
		if err != nil {
			// Nie istnieje więc można zacząć robić co innego
			return true
		}
	}

	// Jednostka robi coś innego, jest zajęta
	return false
}

func (u *unit) handleUnitTarget(targetedUnit *unit, bState *battleState) {
	u.Target = targetReference{
		Kind:     targetUnit,
		ID:       uint(targetedUnit.ID),
		Position: point{X: targetedUnit.X, Y: targetedUnit.Y},
	}

	coords, err := u.findApproachTileForTarget(u.Target, bState)
	if err != nil {
		u.setIdleWithReason("nie można znaleźć drogi do wrogiej jednostki")

		return
	}

	u.Approach = coords
	u.Target.Position = coords

	u.executeActionBasedOnDistance(bState)
}

func (u *unit) handleBuildingTarget(targetedBuilding *building, bState *battleState) {
	// @reminder: tymczasowe, później trzeba to posprzątać, bo findApproachTileForTarget powiela
	bldCenterX, bldCenterY, ok := targetedBuilding.getCenter()
	if !ok {
		u.setIdleWithReason("cel (budynek) jest nieprawidłowy")

		return
	}

	u.Target = targetReference{
		Kind:     targetBuilding,
		ID:       uint(targetedBuilding.ID),
		Position: point{X: bldCenterX, Y: bldCenterY},
	}

	coords, err := u.findApproachTileForTarget(u.Target, bState)
	if err != nil {
		u.setIdleWithReason("nie można znaleźć drogi do wrogiego budynku")

		return
	}

	// @reminder: wygląda to bardzo podejrzanie, że „podejście” do budynku jest tym samym, co cel ataku!
	u.Approach = coords
	u.Target.Position = coords

	u.executeActionBasedOnDistance(bState)
}

func (u *unit) handleTargetReached() {
	if u.Command == cmdUMilking {
		return
	}

	u.clearPath()

	// Dotarcie do Approach nie gwarantuje, że cel jest w zasięgu (mógł się ruszyć).
	// Stan akcji zatwierdzi „handler” rozkazu po sprawdzeniu zasięgu i gotowości
	if u.Command.isInteraction() {
		return
	}

	u.setIdle()
}
