package main

import (
	"math"
)

// attack zadaje obrażenia celowi lub ustawia ruch w jego kierunku.
func (u *unit) attack(bState *battleState) {
	// 1. Bierzemy wskaźnik do celu
	target, err := bState.resolveTarget(u.Target)
	if err != nil {
		u.setIdleWithReason(err.Error())

		return
	}

	// 2. Sprawdzamy cel
	err = u.validateAttackTarget(target)
	if err != nil {
		u.setIdleWithReason(err.Error())

		return
	}

	// 4. Sprawdzanie zasięgu
	if u.canAttackTarget(target) {
		u.faceTarget(target)

		proj, ok := u.performAttack(target, bState)
		if !ok {
			// Brak many na czarodziejski pocisk - ataku nie było.
			// @todo: @reminder: muszę zweryfikować
			u.setIdleWithReason("nieudany atak stzrelecki (chyba brak many)")
			return
		}

		u.enterState(stateAttacking)
		u.Delay = 10

		if proj != nil {
			bState.Projectiles = append(bState.Projectiles, proj)
			u.Delay = 12
		}

		u.setRecovery(u.attackInterval(), moveRecoveryAttack)
		u.handleTargetPostAttack(target)

		return
	}

	// Jeśli cel oddalił się, gonimy go
	// ! trzeba posprzątać
	whereToGo, err := u.findApproachTileForTarget(u.Target, bState)
	if err != nil {
		return
	}

	u.invalidatePathForRecalculation()

	u.enterState(stateMoving)
	u.Approach = whereToGo
}

// performAttack zwraca pocisk (nil dla wręcz) oraz czy atak się udał.
func (u *unit) performAttack(target *combatTarget, bState *battleState) (*projectile, bool) {
	if u.AttackRange > 1 {
		return u.performRangedAttack(target, u.Damage)
	}

	u.performMeleeAttack(target, u.Damage, bState)

	return nil, true
}

func (u *unit) performRangedAttack(target *combatTarget, damage uint16) (*projectile, bool) {
	targetCoords, ok := u.getRangedTargetCoords(target)
	if !ok {
		return nil, false
	}

	// Mechanizm odejmowania many za rzucenie magicznego pocisku
	if u.Type.isCaster() && !u.tryToDecreaseMana(u.getProjectileManaCost()) {
		return nil, false // niewypał: brak many
	}

	projParams := projectileParameters{
		owner:        u.Owner,
		spawnX:       uint16(u.X),
		spawnY:       uint16(u.Y),
		targetX:      uint16(targetCoords.X),
		targetY:      uint16(targetCoords.Y),
		missileKind:  unitTypeToMissileType(u.Type),
		damage:       damage,
		friendlyfire: u.AllowFriendlyFire,
	}

	proj := spawnProjectile(projParams)

	handleGainExperience(u, target)

	return proj, true
}

// @reminder: zdobywanie doświadczenia jest niezależne od wyniku ataku. Wykonał atak→gainExperience().
func (u *unit) performMeleeAttack(target *combatTarget, damage uint16, bState *battleState) {
	if target.isAlive() {
		target.takeDamage(damage)
		handleGainExperience(u, target)
	} else if target.tile.isTree() {
		target.tile.accumulateTreeCuts(bState)
	}
}

func (u *unit) repair(targetBuilding *building, amount uint16) {
	if !targetBuilding.repair(amount) {
		u.setIdleWithReason("naprawa ukończona")
	}
}

func (u *unit) build(targetBuilding *building, amount uint16) {
	if !targetBuilding.build(amount) {
		u.setIdleWithReason("budowa ukończona")
	}
}

// @reminder: najprawdopodobniej objectResolver nie jest prawidłowo użyty i będzie wyrzucony.
// @reminder: wydaje mi się, że każde „idle” ustawiane wewnątrz tej metody jest zbyteczne.
// @reminder: jeśli będę chciał dodać nowy czar, to muszę pamiętać o ustawieniu u.faceTarget(target).
//    inaczej jednostka nie będzie miała odpowiedniego wyglądu.
// @todo: brakuje ustawienia uruchomienia (animacji) ataku przy rzucaniu czarów.
func (u *unit) castSpell(pathfindingBudget int, bState *battleState) {
	if !u.canActNow() {
		return
	}

	switch u.CurrentSpell {
	case spellMagicShield:
		if u.castMagicShield() {
			u.setIdleWithReason("czarodziejska tarcza rzucona")
		} else {
			u.Delay = u.MaxDelay
		}

	case spellMagicSight:
		if u.castMagicSight(bState.Board) {
			u.setIdleWithReason("wizja rzucona")
		} else {
			u.Delay = u.MaxDelay
		}

	case spellMagicShower:
		if u.canAttackTargetFromCurrentPosition(bState) {
			target, err := bState.resolveTarget(u.Target)
			if err == nil {
				u.faceTarget(target)
			}
			u.enterState(stateCastingSpell)
			u.castMagicShower(bState)
		} else {
			u.enterState(stateMoving)
			u.move(pathfindingBudget, bState)
		}

	case spellNone:
		// Nigdy nie powinno się przytrafić
		panic("castSpell, przypadek spellNone")

	default:
		// Nigdy nie powinno się przytafić
		panic("castSpell, przypadek domyślny")
	}
}

// @reminder: przechodzenie w idle powinno być inaczej załatwione.
func (u *unit) castMagicShield() bool {
	// 0. Jeśli już jest magiczna tarcza, to nie można rzucić nowej
	if u.hasMagicShield {
		return false
	}
	// 1. Odejmujemy potrzebną manę
	// @todo: sprawdź ile rzeczywiście kosztowała
	if !u.tryToDecreaseMana(spellCostMagicShield) {
		return false
	}

	// 2. aktywujemy efekt
	u.hasMagicShield = true
	// 3. Ustalamy ile ma trwać
	// @todo: sprawdź ile rzeczywiście trwała
	u.MagicShieldCooldown = spellDurationMagicShield

	return true
}

// magicShowerProjsBuffer jest buforem wielokrotnego użytku wyłącznie na potrzeby
// jednego wywołania u.magicShower().
//
// Działania jednostek wykonują się ciągiem (w najsampierw A, potem B), a zawartość zwracanego wycinka jest
// natychmiast kopiowana do bState.Projectiles za pomocą append().
// Dlatego inna jednostka (B) rzucająca czar w tej samej klatce, co jednostka (A)
// nie nadpisuje wskaźników wykorzystywanych przez (A)
var magicShowerProjsBuffer = make([]*projectile, 3)

// Metoda odpowiedzialna za gromobicie i deszcz ognia.
func (u *unit) magicShower(bState *battleState) []*projectile {
	// 0. Koszt czaru
	if u.Mana < spellBufferMagicShower || !u.tryToDecreaseMana(spellCostMagicShower) {
		return nil
	}

	// 1. Tworzymy czarodziejski deszcz
	damage, missileKind, ok := u.resolveMagicShowerStats()
	if !ok {
		return nil
	}

	targetPosition := &u.Target.Position

	// 2. Bezpiecznik pozycji początkowej tworzonych pocisków
	spawnY := targetPosition.Y

	if spawnY >= 4 {
		spawnY -= 4
	} else {
		spawnY = 0
	}

	projIndex := 0

	// 3. Tworzenie opadów
	for offset := -1; offset <= 1; offset++ {
		spawnX := int(targetPosition.X) + offset

		if spawnX < 0 || spawnX >= int(boardMaxX) {
			continue
		}

		// @reminder: targetX jest taki sam jak spawnX więc pomijam tutaj.
		projParameters := projectileParameters{
			owner:       u.Owner,
			spawnX:      uint16(spawnX),
			spawnY:      uint16(spawnY),
			targetY:     uint16(targetPosition.Y),
			missileKind: missileKind,
			damage:      damage,
		}

		proj := spawnMagicShowerProjectile(projParameters)

		if proj != nil {
			magicShowerProjsBuffer[projIndex] = proj
			projIndex++
		}

		// 4. Przyzanie doświadczenia za zaatakowanie
		hitTile := &bState.Board.tiles[spawnX][targetPosition.Y]
		target := &combatTarget{unit: hitTile.unit, building: hitTile.building, tile: hitTile}

		if target.isAlive() {
			handleGainExperience(u, target)
		}
	}

	return magicShowerProjsBuffer[:projIndex]
}

// @reminder: przechodzenie w idle powinno być inaczej załatwione.
func (u *unit) castMagicShower(bState *battleState) {
	// Czarodziejski deszcz pada na trzy wybrane kafelki na planszy.
	// Celem jest wybrana przez gracza pozycja a nie budynki lub jednostki.
	newProjs := u.magicShower(bState)

	if len(newProjs) > 0 {
		u.setActionTimings(actCastShower)
		u.setIdleWithReason("czar rzucony")

		bState.Projectiles = append(bState.Projectiles, newProjs...)
	} else {
		u.setIdleWithReason("nieudane rzucenie czarodziejskiego deszczu")
	}
}

// @reminder: Metoda castMagicSight jest obecnie zapchajdziurą. Nie została nigdy sprawdzona.
//             Nie było żadnych prób. Najprawdopodobniej zawiera błędy, ale będę
//             dopiero nad tym pracować (patrz @todo). Zawarty w niej kod służy
//             jedynie li uchwyceniu zamiaru oraz opisu, co czar ma docelowo robić.
// @todo: ogarnij tę metodę.
// @reminder: przechodzenie w idle powinno być inaczej załatwione.
func (u *unit) castMagicSight(board *boardData) bool {
	if u.Mana >= spellCostMagicSight {
		u.Mana -= spellCostMagicSight

		revealRadius := spellCostRangeMagicSight
		for i := u.X - revealRadius; i <= u.X+revealRadius; i++ {
			for j := u.Y - revealRadius; j <= u.Y+revealRadius; j++ {
				if i <= boardMaxX && j <= boardMaxY {
					// @todo: czemu 18?!
					if math.Abs(float64(u.X-i))+math.Abs(float64(u.Y-j)) < 18 {
						board.tiles[i][j].visibility = visibilityVisible
					}
				}
			}
		}
	}

	// @reminder: nie ma sensu, ale ucisza błąd kompilacji
	return true
}

// Metoda ta służy pastuchom (unitShepherd) do kradzieży wrogich krów.
// @todo: sprawdź w pierwowzorze jakie było opóźnienie przy skradnięciu krowy.
func (u *unit) stealCow(bState *battleState) {
	// 0. Sprawdzamy, czy mamy miejsce na nową jednostkę
	ownerPopulation := bState.getPlayerState(u.Owner).CurrentPopulation
	canIncreasePopulation := ownerPopulation < maxUnitsPerPlayer

	if !canIncreasePopulation {
		// Nie mamy miejsca na nową jednostkę
		u.setIdleWithReason("Nie ma miejsca dla krowy")

		return
	}
	// 1. Sprawdzamy, czy wroga krowa
	targetedCow, ok := bState.getUnitByID(unitID(u.Target.ID))
	if !ok {
		// nie udało się wziąć jednostki, może zdechła?
		u.setIdleWithReason("Krowy nie ma")

		return
	}

	if targetedCow.Type != unitCow {
		u.setIdleWithReason("To nie jest krowa")

		return
	}

	if u.Owner == targetedCow.Owner {
		// Krowa jest nasza, nie możemy jej skraść
		u.setIdleWithReason("Krowa już jest nasza")

		return
	}
	// Padliną nie jesteśmy zainteresowani
	if !targetedCow.Exists || targetedCow.HP == 0 {
		u.setIdleWithReason("Zdechła krowa")
		return
	}

	// 2. Zmniejszamy populację właściciela krowy
	bState.decreasePopulation(targetedCow.Owner)
	// 3. Zwiększamy populację właściciela pastucha
	bState.getPlayerState(u.Owner).CurrentPopulation++
	// 4. Zmieniamy właściciela krowy
	targetedCow.Owner = u.Owner
	// 5. Krowa musi wybrać sobie nową oborę
	//    Jednocześnie nie zajmuje ona w niej miejsca.
	//    Dlatego nie zmieniam targetedCow.BelongsTo.Food
	targetedCow.BelongsTo = nil

	// Udało się więc pastuch wykonał rozkaz, zerujemy
	u.setIdleWithReason("Krowa skradziona")
	u.setActionTimings(actSteal)
}
