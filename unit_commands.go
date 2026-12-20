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
	// ŁATANIE DZIURY W KOMPLETOWANIU ROZKAZÓW DLA JEDNOSTEK
	// @reminder: Łatanie dziury w kompletowaniu rozkazów dla jednostek
	// @todo: ogarnij to łatanie, bo nie powinno to tutaj być! - 02.07.2026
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
		// Nie wymaga interakcji, np. cmdMove, to cel jest miejscem w które się udajemy
		approach = cmd.Target.Position
	}

	// ! tutaj się zastanawiam, co zrobić
	if cmd.ActionType == cmdUAttack {
		target, err := bState.resolveTarget(cmd.Target)
		if err != nil {
			return
		}

		if !u.canAttack(target) {
			return
		}
	}

	// Przekazujemy cel oraz podejście
	u.prepareForNewCommand(cmd.ActionType, cmd.Target, approach)
	needsMovement := (approach.X != u.X || approach.Y != u.Y)
	u.applyCommandState(cmd.ActionType, needsMovement)
}

func (u *unit) setIdleWithReason(reason string) {
	fmt.Println(reason)

	u.State = stateIdle
	u.setAnimationType()
	u.Command = cmdUIdle
	u.clearPath()
	u.AllowFriendlyFire = false

	// 25.04.2026 dodaję czyszczenie celu, bo powoduje niespójność w stanie
	// bez tego jednostka jednocześnie jest bezczynna, jak i ma cel do ataku!
	u.Target = targetReference{}
	u.Approach = point{}
}

// @reminder: @todo: ustawianie rodzaju uruchomienia w tym miejscu nie jest
// najlepszym pomysłem. Przez to muszę polować na u.AnimationType w różnych
// miejscach zamiast mieć jedno łatwe w utrzymaniu skupisko.
func (u *unit) applyCommandState(command commandType, needsMovement bool) {
	if needsMovement && command.isInteraction() {
		u.State = stateMoving
		u.setAnimationType()

		return
	}

	switch command {
	case cmdUAttack, cmdUStealCow:
		u.State = stateAttacking
		u.setAnimationType()
		u.AnimationCounter = 0
	case cmdUMove, cmdUFlee:
		u.State = stateMoving
		u.setAnimationType()
	case cmdUStop:
		u.State = stateIdle
		u.setAnimationType()
		u.Command = cmdUIdle
	case cmdUCastSpell:
		u.State = stateCastingSpell
		u.setAnimationType()
		u.AnimationCounter = 0
	case cmdUGraze:
		u.State = stateGrazing
	case cmdUBuild:
		u.State = stateBuilding
	case cmdURepair:
		u.State = stateRepairing
	case cmdBMilking:
		u.State = stateMilking
	default:
		panic("coś poszło pieruńsko źle w applyCommandState")
	}
}

func (u *unit) executeCommandAction(pathfindingBudget int, bState *battleState) {
	switch u.Type {
	case unitCow:
		u.handleCowBehavior(pathfindingBudget, bState)
	default:
		u.executeStandardUnitCommand(pathfindingBudget, bState)
	}
}

func (u *unit) executeStandardUnitCommand(pathfindingBudget int, bState *battleState) {
	switch u.Command {
	case cmdUMove:
		u.move(pathfindingBudget, bState)
	case cmdUAttack:
		if u.canAttackTargetFromCurrentPosition(bState) {
			u.State = stateAttacking
			u.setAnimationType()
			u.clearPath()

			if u.Delay == 0 && u.AttackCooldown == 0 {
				u.attack(bState)
			}

		} else {
			u.State = stateMoving
			u.setAnimationType()

			if approach, err := u.findApproachTileForTarget(u.Target, bState); err == nil {
				u.Approach = approach
				u.invalidatePathForRecalculation()
			}

			u.move(pathfindingBudget, bState)
		}
	case cmdUBuild, cmdURepair:
		u.handleWorkCommand(pathfindingBudget, bState)

	case cmdUCastSpell:
		u.castSpell(pathfindingBudget, bState)

	case cmdUIdle, cmdUStop:
		u.actOnIdle(bState)
	case cmdUStealCow:
		// Sprawdzam, czy dochodzi do tego miejsca.
		// u.stealCow
		fmt.Println("KRADZIEJ! KRADZIEJ!")
		if u.canAttackTargetFromCurrentPosition(bState) {
			u.State = stateAttacking
			u.setAnimationType()
			u.clearPath()

			if u.Delay == 0 && u.AttackCooldown == 0 {
				u.stealCow(bState)
			}
		} else {
			u.State = stateMoving
			u.setAnimationType()

			if approach, err := u.findApproachTileForTarget(u.Target, bState); err == nil {
				u.Approach = approach
				u.invalidatePathForRecalculation()
			}

			u.move(pathfindingBudget, bState)
		}

	default:
		panic("coś poszło pieruńsko źle w executeStandardUnitCommand")
	}
}

func (u *unit) handleWorkCommand(pathfindingBudget int, bState *battleState) {
	// 1. Zasięg
	if !u.canAttackTargetFromCurrentPosition(bState) {
		u.State = stateMoving
		u.setAnimationType()

		u.move(pathfindingBudget, bState)

		return
	}

	// 2. Pobieramy cel
	target, err := bState.resolveTarget(u.Target)
	if err != nil || target.Building == nil {
		u.setIdleWithReason("cel prac zniknał lub nie jest budynkiem")

		return
	}

	u.faceTarget(target)

	// 3. Ustawiamy odpowiedni stan
	if u.Command == cmdUBuild {
		u.State = stateBuilding
	} else {
		u.State = stateRepairing
	}

	u.setAnimationType()
	// u.AnimationFrame = 0

	u.clearPath()

	// 4. Ustalamy ile da jedna jednostka pracy
	var amount uint16

	switch u.Owner {
	case bState.HumanPlayerState.PlayerID:
		amount = repairAmountPlayer
	case bState.AIEnemyState.PlayerID:
		amount = repairAmountAI
	}

	// 5. Wykon
	if u.Command == cmdUBuild {
		u.build(target.Building, amount)
	} else {
		u.repair(target.Building, amount)
	}

	u.Delay = u.MaxDelay
}

func (u *unit) canAttackTargetFromCurrentPosition(bState *battleState) bool {
	if bState.Board.Tiles[u.X][u.Y].IsBurning {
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

	// @reminder: dzięki temu sprawdzeniu jednostki idące ściąć drzewo nie ładują się w
	//   miejsce, na które zaraz spadnie. Bez tego ignorowałyby bezpieczne podejście.
	// bez u.Command == cmdUAttack lub sprawdzenia czy cel jest drzewem psuje się rzucanie czarów.
	if u.Type == unitAxeman && u.Target.Kind == targetTile && u.Command == cmdUAttack {
		if u.X == target.Tile.X-1 && u.Y == target.Tile.Y {
			return false
		}
	}

	distance := u.calculateDistanceToTarget(target)

	return distance <= u.AttackRange
}

// @reminder: o ile kojarzę to tutaj korzystam ze złego sposobu obliczania odległości.
//    Powinna być odległość Czebyszewa.
func (u *unit) calculateDistanceToTarget(target *combatTarget) uint8 {
	if target.Unit != nil {
		return uint8(math.Max(
			math.Abs(float64(int(u.X)-int(target.Unit.X))),
			math.Abs(float64(int(u.Y)-int(target.Unit.Y))),
		))
	}

	if target.Building != nil {
		return getDistanceToUnit(target.Building.Type, target.Building.OccupiedTiles[0], u.X, u.Y)
	}

	// Atak na drzewo
	return uint8(math.Max(
		math.Abs(float64(int(u.X)-int(target.Tile.X))),
		math.Abs(float64(int(u.Y)-int(target.Tile.Y))),
	))
}

func (u *unit) calculateApproachTile(targetRef targetReference, bState *battleState) (point, error) {
	if u.CurrentSpell != spellNone {
		approachTile, err := u.findApproachTileForSpell(targetRef.Position, bState.Board)
		if err != nil {
			return point{}, err
		}

		return approachTile, nil
	}

	// Budynki, jednostki i drzewa jako cel
	return u.findApproachTileForTarget(targetRef, bState)
}

func (u *unit) findApproachTileForSpell(targetPosition point, board *boardData) (point, error) {
	switch u.CurrentSpell {
	case spellMagicShower:

		validCoords, ok := findTileForAttacking(u, nil, nil, &targetPosition, board)
		if !ok {
			return point{}, fmt.Errorf("nie ma podejścia do celu")
		}

		return findBestReachableTile(u, validCoords, board)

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

	var targetU *unit

	var targetBld *building

	var targetTree *point

	switch {
	case target.Building != nil && (target.Building.Exists || target.Building.Type == buildingBridge):
		targetBld = target.Building
	case target.Unit != nil && target.Unit.Exists:
		targetU = target.Unit
	case target.Tile != nil: //&& target.Tile.isTree():
		targetTree = &targetRef.Position
	}

	validCoords, ok := findTileForAttacking(u, targetU, targetBld, targetTree, bState.Board)
	if !ok {
		return point{}, fmt.Errorf("nie ma podejścia do celu: %t", ok)
	}

	return findBestReachableTile(u, validCoords, bState.Board)
}

// Sprawdza, czy jednostka może zaatakować wybrany cel.
func (u *unit) canAttack(target *combatTarget) bool {
	switch {
	case target.Tile != nil:
		// Pole z drzewem, sprawdzamy, czy możemy je niszczyć
		return target.Tile.isTree() && u.canDamageTree(target.Tile)

	case target.Unit != nil:
		// Nie możemy okaleczyć samego siebie
		if u.Type == unitShepherd {
			// Pastuj jest niegroźny
			return false
		}

		return target.Unit.Exists && target.Unit.ID != u.ID
	case target.Building != nil:
		return canAttackBuilding(u.Type, target.Building)
	default:
		// Wydaje się, że cel nie istnieje
		return false
	}
}

// Sprawdza, czy jednostka może zaatakować wybrany budynek.
func canAttackBuilding(attackerType unitType, targetBuilding *building) bool {
	switch {
	// @reminder: ten przypadek obsługuje ukończone mosty.
	case !targetBuilding.Exists:
		return false
	case attackerType == unitMage || attackerType == unitShepherd:
		return false
	case targetBuilding.Type == buildingPalisade && !attackerType.canDamagePalisades():
		return false
	default:
		return true
	}
}

func (u *unit) validateAttackTarget(target *combatTarget) error {
	isFriendly := (target.Unit != nil && target.Unit.Owner == u.Owner) ||
		(target.Building != nil && target.Building.Owner == u.Owner)

	if isFriendly && !u.AllowFriendlyFire {
		return fmt.Errorf("atak na jednostkę sojuszniczą niedozwolony")
	}

	if target.Building != nil {
		if target.Building.Type == buildingPalisade && !u.Type.canDamagePalisades() {
			return fmt.Errorf("jednostka nie może niszczyć palisad")
		}

		if target.Building.HP == 0 {
			return fmt.Errorf("budynek zburzony")
		}
	}

	if target.Unit != nil && target.Unit.HP == 0 {
		return fmt.Errorf("cel już ubity")
	}

	if target.Tile != nil && !target.Tile.isStandingTree() {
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
	case target.Unit != nil:
		return &point{X: target.Unit.X, Y: target.Unit.Y}, true
	case target.Building != nil:
		return getClosestOccupiedTile(&point{X: u.X, Y: u.Y}, &target.Building.OccupiedTiles)
	case target.Tile != nil: // drzewa dla unitPriest
		return &point{X: target.Tile.X, Y: target.Tile.Y}, true

	}

	return nil, false
}

func (u *unit) handleTargetPostAttack(target *combatTarget) {
	// Sprawdź czy cel przestał istnieć LUB ma 0 HP
	var targetDestroyed bool

	if target.Unit != nil && (!target.Unit.Exists || target.Unit.HP == 0) {
		targetDestroyed = true
	}

	if target.Building != nil {
		if target.Building.Type == buildingBridge {
			targetDestroyed = false
		} else if !target.Building.Exists || target.Building.HP == 0 {
			targetDestroyed = true
		}
	}

	if targetDestroyed {
		u.setIdleWithReason("cel zniszczony")
	} else {
		u.State = stateAttacking
		u.setAnimationType()
		u.AnimationFrame = 0
	}
}

// @todo: o ile pamiętam, to jest do poprawy
func (u *unit) findNearestPalisade(bState *battleState, radius uint8,
) *building {
	var best *building
	minD := math.MaxFloat64

	for _, pal := range bState.Buildings {
		if pal == nil || !pal.Exists || pal.Type != buildingPalisade {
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

	if palisade == nil || !palisade.Exists || palisade.Type != buildingPalisade {
		return false
	}

	palCenterX, palCenterY, _ := palisade.getCenter()

	for _, bld := range bState.Buildings {
		if bld == nil || !bld.Exists || bld.Owner == u.Owner || bld.Type == buildingPalisade || bld.ID == palisade.ID {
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
//    samoistnie na wrogie budynki.
func (u *unit) handleTargetSearchForAI(bState *battleState) {
	isPalisadeBreaker := u.Type.canDamagePalisades()

	primaryTargetUnit, primaryTargetBuilding, foundPrimary := findNearestEnemyExtended(u, bState)

	if isPalisadeBreaker && foundPrimary && primaryTargetBuilding != nil && primaryTargetBuilding.Exists {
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

// @todo: nie pamiętam po co to, chyba tylko do odsiania obiektów, których jednostka
//   „nie widzi”. Tutaj trzeba będzie dać poprawkę na to, czy gracz odsłonił kafelek.
func (u *unit) executeActionByDistance(distance uint8) {
	if distance > u.SightRange {
		u.setIdleWithReason("cel poza zasięgiem widzenia")

		return
	}

	u.Command = cmdUAttack

	if distance <= u.AttackRange {
		// Cel w zasięgu, od razu przechodzimy do ataku
		u.State = stateAttacking
		u.setAnimationType()
		u.AnimationFrame = 0
		u.AnimationCounter = 0
	} else {
		// Cel poza zasięgiem, przechodzimy w stan ruchu do wyliczonego ApproachX/Y
		u.State = stateMoving
		u.invalidatePathForRecalculation()
		u.facePoint(u.Approach)
	}
}

func (u *unit) executeActionBasedOnDistance(bState *battleState) {
	target, err := bState.resolveTarget(u.Target)
	if err != nil {
		u.setIdleWithReason("cel przestał istnieć lub jest nieosiągalny")

		return
	}

	distance := u.calculateDistanceToTarget(target)
	u.executeActionByDistance(distance)
}

// @reminder: dla bezczynnych jednostek. Nie powinna się sama zadaniować.
func (u *unit) actOnIdle(bState *battleState) {
	if !u.canActOnIdle() {
		return
	}

	if !u.isReadyToAct(bState) {
		return
	}

	if bState.Board.Tiles[u.X][u.Y].IsBurning {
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

			electedTile := &bState.Board.Tiles[checkX][checkY]

			if !electedTile.IsBurning && electedTile.GhostEffect && electedTile.Unit == nil &&
				isWalkableUnit(bState.Board, uint8(checkX), uint8(checkY), u) {
				safeTiles = append(safeTiles, point{X: uint8(checkX), Y: uint8(checkY)})
			}
		}
	}

	if len(safeTiles) == 0 {
		return
	}

	target, err := findBestReachableTile(u, safeTiles, bState.Board)
	if err != nil {
		return
	}

	u.Command = cmdUMove
	u.Approach = target
	u.State = stateMoving
	u.invalidatePathForRecalculation()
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

func (u *unit) handleTargetReached(bState *battleState) {
	if u.Command == cmdBMilking {
		return
	}

	u.clearPath()

	switch u.Command {
	case cmdUAttack:
		u.State = stateAttacking
		// u.attack(bState)
		u.setAnimationType()
		u.Delay = 1

		return
	case cmdUCastSpell:
		u.State = stateCastingSpell
		u.setAnimationType()
		u.AnimationFrame = 0
		u.AnimationCounter = 0
	case cmdUBuild, cmdURepair:
		u.work(bState)
	case cmdBMilking:
		return // @reminder: próba odkorkowania krów
	default:
		u.setIdle()
	}
}

func (u *unit) work(bState *battleState) {
	target, err := bState.resolveTarget(u.Target)
	if err != nil || target.Building == nil {
		u.setIdleWithReason("cel budywy/naprawy przepadł")

		return
	}

	var amount uint16

	switch u.Owner {
	case bState.PlayerID:
		amount = repairAmountPlayer
	case bState.AIPlayerID:
		amount = repairAmountAI
	}

	if u.Command == cmdUBuild {
		u.State = stateBuilding
		u.build(target.Building, amount)
	} else {
		u.State = stateRepairing
		u.repair(target.Building, amount)
	}
}
