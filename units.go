package main

// units.go

import (
	"fmt"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// isCaster zwraca true jeżeli dana jednostka czaruje.
func (ut unitType) isCaster() bool {
	return ut == unitMage || ut == unitPriest || ut == unitPriestess
}

// isMagical zwraca true jeżeli dana jednostka ma MaxMana > 0.
func (ut unitType) isMagical() bool {
	return ut.isCaster() || ut == unitUnknown
}

// liveUnit zwraca true dla żywych jednostek, usunięte lub dopiero zabite = false
func (u *unit) isAlive() bool {
	return u != nil && u.Exists
}

// increaseManaUnit zwiększa manę jednostki o amount.
// Pilnuje, aby u.Mana <= u.MaxMana.
func (u *unit) increaseManaUnit(amount uint16) {
	// @reminder: sprawdź, czy sprawdzanie !u.Exists ma sens
	if !u.Exists || amount == 0 {
		return
	}

	// @reminder: najwięcej many ma unitMage i unitUnknown 15 poziomu, tj. 60+280=340.
	// Czyli nie ma możliwości, aby przyrost many przekroczył górną granicę
	// uint16 i „przekręcił się” w okolice zera. Dlatego nie ma bezpiecznika.
	u.Mana += amount

	if u.Mana > u.MaxMana {
		u.Mana = u.MaxMana
	}
}

// tryToDecreaseMana zmniejsza manę o amount oraz zwraca prawda. Jeśli u.Mana < amount, to zwraca fałsz.
func (u *unit) tryToDecreaseMana(amount uint16) bool {
	if !u.Exists {
		return false
	}

	if u.Mana < amount {
		return false
	}

	u.Mana -= amount

	return true
}

// increaseHPUnit zwiększa punkty życia o amount. Pilnuje, aby u.HP <= u.MaxHP.
func (u *unit) increaseHPUnit(amount uint16) {
	if !u.Exists {
		return
	}

	u.HP += amount

	if u.HP > u.MaxHP {
		u.HP = u.MaxHP
	}
}

// @reminder: jeszcze nie usuwam, być może się przyda.
// decreaseHPUnit dla każdej istniejącej jednostki zmniejsza PŻ o amount.
// Pilnuje, aby ustawić u.Exists = false.
func (u *unit) decreaseHPUnit(amount uint16) {
	if !u.Exists {
		return
	}

	u.HP -= amount

	if u.HP > 0 {
		return
	}

	u.HP = 0
	u.Exists = false
}

// ============================================================================
// LOGIKA JEDNOSTEK
// ============================================================================

// @reminder: jest to metoda odpowiadająca za aktualizowanie wszystkiego w jednostce.
/*
Podejrzewam, że:
1) branie bState *battleState jako argumentu, czyli „całego świata gry” jest efektem poważnego błędu.
2) są tutaj zbyteczne rzeczy, które już robię w innej części kodu
3) uda się mocno odchudzić kod bez utraty funkcjonalności
4) nie przystaje on do aktualnej architektury
5) utknę na długie tygodnie - 11.07.2026

Chyba będzie najlepiej jeśli zacznę iść od samego spodu. W ten sposób zmiany same wypłyną i będą oczywiste
po spojrzeniu na sygnatury i zmiany w nazwach.


*/
func (u *unit) handleActionRecovery(currentTick uint16) {
	if currentTick%logicSpeedDivisor == 0 {
		if u.actionRecovery > 0 {
			u.actionRecovery--
		}

		if u.moveRecovery > 0 {
			u.moveRecovery--
		}
	}
}

func (u *unit) handleDelay(currentTick uint16) bool {
	if u.State == stateIdle {
		u.Delay = u.MaxDelay

		return false
	}

	if u.Delay <= 0 {
		return false
	}

	if currentTick%logicSpeedDivisor != 0 {
		return true
	}

	u.Delay--

	return u.Delay > 0
}

// @todo: ogarnij co to robi, bo zupełnie nie pamiętam.
func (u *unit) handleWaitingToActiveTransition() {
	if u.State == stateWaiting {
		u.State = u.determineActiveStateFromCommand()
		u.setAnimationType()
	}
}

func (u *unit) canActNow() bool {
	return u.Delay == 0 && u.actionRecovery == 0
}

// canMoveNow informuje, czy jednostka może rozpocząć ruch.
func (u *unit) canMoveNow() bool {
	return u.moveRecovery == 0
}

// enterState jest jedynym punktem przejścia stanu jednostki nie będącej krową (je dodam później).
func (u *unit) enterState(unitNewState unitState) {
	if u.State == unitNewState {
		return
	}

	u.State = unitNewState
	u.setAnimationType()
	u.AnimationCounter = 0
	u.AnimationFrame = 0

	switch unitNewState {
	case stateAttacking, stateStealingCow, stateBuilding, stateRepairing, stateCastingSpell:
		u.clearPath()
		u.Delay = u.MaxDelay
	case stateIdle:
		u.clearPath()
	case stateMoving, stateWaiting:
		// Ruch się nie skończył więc nie robię u.clearPath()
	}
}

func (u *unit) determineActiveStateFromCommand() unitState {
	if !u.isAtTarget() {
		return stateMoving
	}

	switch u.Command {
	case cmdUMove:
		return stateMoving
	case cmdUAttack:
		return stateAttacking
	case cmdUStealCow:
		return stateStealingCow
	case cmdUGraze:
		return stateGrazing
	case cmdUBuild:
		return stateBuilding
	case cmdURepair:
		return stateRepairing
	case cmdUCastSpell:
		return stateCastingSpell
	default:
		return stateIdle
	}
}

func (ut unitType) canDamagePalisades() bool {
	return ut == unitAxeman || ut == unitPriest
}

func (ct commandType) isInteraction() bool {
	switch ct {
	case cmdUAttack, cmdUBuild, cmdURepair, cmdBPlaceConstruction, cmdUCastSpell, cmdUStealCow:
		return true
	default:
		return false
	}
}

// caDamageTree sprawdza, czy jednostka może zaatakować dane drzewo.
func (u *unit) canDamageTree(treeTile *tile) bool {
	if !treeTile.isStandingTree() || treeTile.isBurning {
		return false
	}

	switch u.Type {
	case unitPriest:
		return true
	case unitAxeman:
		return treeTile.isDryTree()
	default:
		return false
	}
}

func (u *unit) prepareForNewCommand(cmdType commandType, target targetReference, approach point) {
	u.clearPath()
	u.Command = cmdType
	u.Target = target
	u.Approach = approach

	// Jawny rozkaz przerywa bieżącą czynność
	// @todo: @reminder: tutaj może kryć się błąd oznaczony w u.teleport()
	u.setRecovery(0, 0)
	u.Delay = 0

	u.facePoint(approach)
}

func (u *unit) setIdle() {
	u.enterState(stateIdle)
	u.Command = cmdUIdle
	u.clearPath()
	u.RetryAttempts = 0
	u.AllowFriendlyFire = false
}

func (u *unit) updateMovementAnimation(prevX, prevY uint8) {
	dx := int(u.X) - int(prevX)
	dy := int(u.Y) - int(prevY)

	u.applyDirection(dx, dy)

	u.AnimationCounter++

	if u.AnimationCounter >= animationSpeed {
		u.AnimationCounter = 0
		u.AnimationFrame++

		if u.AnimationFrame >= walkAnimationFrames {
			u.AnimationFrame = 0
		}
	}
}

func (u *unit) faceTarget(target *combatTarget) {
	var tx, ty uint8

	if target.unit != nil {
		tx, ty = target.unit.X, target.unit.Y
	} else if target.building != nil {
		// Dla budynków celujemy w ich środek lub najbliższy punkt
		targetCoords, _ := getClosestOccupiedTile(&point{X: u.X, Y: u.Y}, &target.building.OccupiedTiles)
		tx, ty = targetCoords.X, targetCoords.Y
	} else if target.tile != nil {
		tx, ty = target.tile.x, target.tile.y
	} else {
		return
	}

	dx := 0
	dy := 0

	if tx > u.X {
		dx = 1
	} else if tx < u.X {
		dx = -1
	}

	if ty > u.Y {
		dy = 1
	} else if ty < u.Y {
		dy = -1
	}

	// Ustawiamy wektor kierunku
	if dx != 0 || dy != 0 {
		u.applyDirection(dx, dy)
	}
}

func (u *unit) getProjectileManaCost() uint16 {
	// @reminder: inne typy jednostek nie rzucają magicznych pocisków.
	// Dlatego mam default zwracający zawsze prawdę i nie rozpisałem
	// wszystkich typów.
	switch u.Type { //nolint:exhaustive
	case unitPriestess:
		return magicThunderManaCost
	case unitPriest:
		return magicFireManaCost
	case unitMage:
		return magicGhostManaCost
	default:
		return 0
	}
}

// Atak bierze z attackInterval()
type actionKind uint8

const (
	actRepair actionKind = iota
	actBuild
	actSteal
	actCastShower
	actTeleport
)

// Przerwy do rozpoczęcia ruchu po czynności
const (
	moveRecoveryAttack   uint = 40
	moveRecoveryWork     uint = 40
	moveRecoverySteal    uint = 40
	moveRecoveryCast     uint = 40
	moveRecoveryTeleport uint = 40
)

// Odstępny pomiędzy czynnościami innych niż atak. Ataki korzysta z attackInterval()
const (
	workInterval       uint = 25  // @reminder: budowa i naprawa działa
	stealInterval      uint = 100 // @todo: nie sprawdzałem
	castShowerInterval uint = 100 // @todo: można natychmiastowo rzucić kolejny czarodziejski czar, nie działa na moje oko
	teleportInterval   uint = 100 // @todo: wydaje się nie działać.
	// Mag może teleportować się dużo szybciej niż drwale przy workInterval = 100 pracują
)

// zwraca odstępny dla poszczególnych czynności.
// delay, czas pomiędzy działaniami (naprawa-przerwa-naprawa), czas do ruchu (rzucenie czaru-ruch)
func (u *unit) timingsFor(kind actionKind) (uint16, uint, uint) {
	switch kind {
	case actRepair, actBuild:
		return 10, workInterval, moveRecoveryWork
	case actSteal:
		return 10, stealInterval, moveRecoverySteal
	case actCastShower:
		return 12, castShowerInterval, moveRecoveryCast
	case actTeleport:
		return 12, teleportInterval, moveRecoveryTeleport
	default:
		return 10, workInterval, moveRecoveryWork
	}
}

// Ustawia przerwy do powtórzenia czynności(actionRecovery)
// i do rozpoczęcia ruchu (moveRecovery).
func (u *unit) setRecovery(interval, moveLock uint) {
	u.actionRecovery = interval
	u.moveRecovery = moveLock
}

func (u *unit) setActionTimings(kind actionKind) {
	postDelay, interval, moveLock := u.timingsFor(kind)
	u.Delay = postDelay
	u.setRecovery(interval, moveLock)
}

// To już chyba nie powinna być metoda jednostki. Nic jej do szczegółów pocisków.
func (u *unit) resolveMagicShowerStats() (damage uint16, missileKind uint8, ok bool) {
	// @reminder: inne rodzaje jednostek nie mają tego czaru więc ich nie wymieniam tutaj.
	switch u.Type {
	case unitPriest:
		return spellDamageFireShower, missileFireRain, true
	case unitPriestess:
		return spellDamageLightningShower, missileLightning, true
	default:
		return 0, 0, false
	}
}

func (u *unit) isLightType() bool {
	return u.Type != unitCommander && u.Type != unitSpearman && u.Type != unitSwordsman &&
		u.Type != unitBear && u.Type != unitUnknown && u.Type != unitCrossbowman
}

func (u *unit) takeDamage(damage uint16) {
	// 0. Sprawdzamy, czy jednostka jest chroniona przed obrażeniami.
	if u.hasMagicShield {
		return
	}

	var finalDamage uint16

	if damage <= u.Armor {
		finalDamage = 1
	} else {
		finalDamage = damage - u.Armor
	}

	if finalDamage <= u.HP {
		u.HP -= finalDamage
	} else {
		u.HP = 0
	}

	u.wasAttacked = true

	createWound(finalDamage, u)
}

func (u *unit) unregisterFromBuilding() {
	if u.BelongsTo != nil {
		// @reminder: metoda unregisterUnit zwraca bool, który ignorujemy
		u.BelongsTo.unregisterUnit(u.ID)
		u.BelongsTo = nil
	}
}

// Na podstawie rodzaju jednostki zwraca indeks potrzebny do
// doboru odpowiedniego przesunięcia duszka w czasie wykonywania działań.
func (ut unitType) getLegacyUnitIndex() int {
	return int(ut)
}

func (u *unit) getAnimationType() animationType {
	switch u.State {
	case stateIdle, stateWaiting, stateMilking:
		return animationIdle
	case stateMoving:
		return animationWalk
	case stateAttacking, stateStealingCow, stateRepairing, stateBuilding, stateCastingSpell:
		return animationFight
	case stateGrazing: // @reminder: 02.08.2026 nie jestem pewien w tej chwili więc dam walkę
		return animationFight
	default:
		return animationIdle
	}
}

func (u *unit) setAnimationType() {
	u.AnimationType = u.getAnimationType()
}

func (u *unit) updateArcherAttackAnimation() {
	if u.AnimationType != animationFight {
		u.AnimationType = animationFight
	}

	// Fazy ataku łucznika:
	// Delay > 4  -> Attack1 / zamach
	// Delay 3..4 -> Attack2 / wystrzał
	// Delay <= 2 -> Idle / złożenie i czekanie
	switch {
	case u.Delay > 4:
		u.AnimStep = 0
	case u.Delay > 2:
		u.AnimStep = 1
	default:
		u.AnimStep = 2
	}

	u.AnimTick = 0

	dir := u.animationDirection()
	u.SpriteID = spriteTable[u.Type][animationFight][dir][u.AnimStep]
}

func (u *unit) animationDirection() uint16 {
	dir := vectorToDirectionIndex(int(u.Direction.X), int(u.Direction.Y))

	if dir != uint16(directionNone) {
		return dir
	}

	if u.AnimationType == animationIdle {
		return uint16(directionNone)
	}

	if last, ok := u.rememberedDirection(); ok {
		return last
	}

	return uint16(directionDown)
}

func (u *unit) rememberDirection(dir uint16) {
	u.Facing = dir + 1
}

func (u *unit) rememberedDirection() (uint16, bool) {
	if u.Facing == 0 {
		return 0, false
	}

	return u.Facing - 1, true
}

func (u *unit) applyDirection(dx, dy int) {
	if dx == 0 && dy == 0 {
		return
	}

	u.Direction = rl.NewVector2(float32(dx), float32(dy))
	u.rememberDirection(vectorToDirectionIndex(dx, dy))
}

func (u *unit) facePoint(p point) {
	dx := int(p.X) - int(u.X)
	dy := int(p.Y) - int(u.Y)

	if dx > 0 {
		dx = 1
	} else if dx < 0 {
		dx = -1
	}

	if dy > 0 {
		dy = 1
	} else if dy < 0 {
		dy = -1
	}

	if dx != 0 || dy != 0 {
		u.applyDirection(dx, dy)
	}
}

func (u *unit) attackInterval() uint {
	switch u.Type {
	case unitUnknown:
		return 15
	case unitAxeman, unitCommander, unitCow, unitShepherd, unitSwordsman:
		return 25
	case unitBear:
		return 35
	case unitArcher, unitSpearman:
		return 65
	case unitCrossbowman:
		return 70
	case unitMage, unitPriest, unitPriestess:
		return 100
	default:
		// @nigdy nie potwinno się przytrafić
		fmt.Println("AAAAAAAA attackInterval się popsuł")
		// dobrze byłoby mieć tutaj panic
		return 25
	}
}
