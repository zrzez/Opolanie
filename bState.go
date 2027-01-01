package main

import (
	"fmt"
	"log"
	"math/rand"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func (bState *battleState) createBuilding(bldType buildingType, topLeftX, topLeftY uint8, owner PlayerID) *building {
	stats, ok := buildingDefs[bldType]
	if !ok {
		log.Printf("BŁĄD: Nieznany rodzaj budynku %d", bldType)

		return nil
	}

	newBld := &building{
		ID:            bState.NextBuildingID,
		Type:          bldType,
		Owner:         owner,
		Exists:        true,
		Armor:         buildingArmor,
		MaxHP:         stats.MaxHP,
		MaxFood:       stats.MaxFood,
		AssignedUnits: make([]unitID, 0, stats.MaxFood),
	}

	bState.NextBuildingID++

	bState.Board.registerBuilding(newBld, topLeftX, topLeftY)
	bState.Buildings = append(bState.Buildings, newBld)

	switch owner {
	case bState.HumanPlayerState.PlayerID:
		bState.HumanPlayerState.CurrentBuildings++
	case bState.AIEnemyState.PlayerID:
		bState.AIEnemyState.CurrentBuildings++
	}

	return newBld
}

func (bState *battleState) placeConstructionSite(bldType buildingType, tileX, tileY uint8, owner PlayerID) *building {
	// 0. Walidacja, być może zbędna
	stats, ok := buildingDefs[bldType]
	if !ok {
		log.Printf("nieznany rodzaj budynku %d", bldType)

		return nil
	}

	// 1. Zasadzamy budowę
	newBld := bState.createBuilding(bldType, tileX, tileY, owner)
	if newBld == nil {
		return nil
	}

	// 2. Ustawiamy jako plac budowy
	newBld.IsUnderConstruction = true
	newBld.HP = initialConstructionHP

	// 3. Wygląd
	bState.Board.applyConstructionGraphics(newBld)

	if bldType.isRegularBuilding() {
		processMapTiles(bState)
	}

	// 4. Informacja dla gracza
	bState.CurrentMessage.text = fmt.Sprintf("Wznoszenie: %s", stats.Name)
	bState.CurrentMessage.duration = 60

	return newBld
}

func (bState *battleState) tryBuildStructure(bldType buildingType, tileX, tileY uint8, owner PlayerID) error {
	stats, ok := buildingDefs[bldType]
	if !ok {
		return fmt.Errorf("nieznany rodzaj budynku")
	}

	ownerState := bState.getPlayerState(owner)

	if ownerState == nil {
		return fmt.Errorf("nieznany właściciel budynku")
	}

	if ownerState.Milk < stats.Cost {
		return fmt.Errorf("za mało mleka")
	}

	ownerState.Milk -= stats.Cost

	if bldType == buildingRoad {
		bState.Board.placeRoad(tileX, tileY)

		return nil
	}

	// Budynki mogą być postawione na nieukończonych palisadach.
	// Taka mechanika wymaga dodatkowego wyczyszczenia planszy.
	if bldType.isRegularBuilding() {
		bState.Board.clearConstructionSite(tileX, tileY, stats)
	} else {
		owner = colorNone
	}

	bState.placeConstructionSite(bldType, tileX, tileY, owner)

	return nil
}

// Zakładamy, że każda palisada tworzona z mapy jest prawidłowo umiejscowiona.
func (bState *battleState) createFinishedPalisade(tileX, tileY uint8) *building {
	// 1. Tworzymy obiekt
	newBld := bState.createBuilding(buildingPalisade, tileX, tileY, colorNone)
	//                                  Palisada zawsze jest niczyja ↑↑↑↑↑
	if newBld == nil {
		return nil
	}

	// 2. Jest to gotowy budynek „zaciągnięty” z mapy
	newBld.IsUnderConstruction = false // niby wartość myślna, ale dla pewności
	newBld.HP = newBld.MaxHP

	// 3. Aktualizujemy tekstury z planszy
	joinPalisade(tileX, tileY, bState.Board)

	return newBld
}

// Zakładamy, że każdy budynek jest prawidłowo umiejscowiony.
func (bState *battleState) createFinishedBuilding(bldType buildingType, tileX, tileY uint8, owner PlayerID) *building {
	// 1. Tworzymy obiekt
	newBld := bState.createBuilding(bldType, tileX, tileY, owner)
	if newBld == nil {
		return nil
	}

	// 2. Jest to gotowy budynek „zaciągnięty” z mapy
	newBld.IsUnderConstruction = false
	newBld.HP = newBld.MaxHP

	// 3. Aktualizujemy tekstury w planszy
	bState.Board.applyFinishedGraphics(newBld)

	return newBld
}

// szuka budynku w battleState.Buildings.
func (bState *battleState) getBuildingByID(bldID buildingID) (*building, bool) {
	for _, bld := range bState.Buildings {
		if bld.ID == bldID {
			return bld, true
		}
	}

	return nil, false
}

// szuka jednostki w battleState.Units.
func (bState *battleState) getUnitByID(uID unitID) (*unit, bool) {
	for _, currentUnit := range bState.Units {
		if currentUnit.ID == uID {
			return currentUnit, true
		}
	}

	return nil, false
}

// Zwraca listę zaznaczonych jednostek, które należą do gracza.
func (bState *battleState) getSelectedUnits() []*unit {
	var selected []*unit

	for _, currentUnit := range bState.Units {
		if currentUnit.IsSelected && currentUnit.Exists && currentUnit.Owner == bState.PlayerID {
			selected = append(selected, currentUnit)
		}
	}

	return selected
}

func (bState *battleState) decreasePopulation(owner PlayerID) {
	switch owner {
	case bState.HumanPlayerState.PlayerID:
		if bState.HumanPlayerState.CurrentPopulation > 0 {
			bState.HumanPlayerState.CurrentPopulation--
		}
	case bState.AIEnemyState.PlayerID:
		if bState.AIEnemyState.CurrentPopulation > 0 {
			bState.AIEnemyState.CurrentPopulation--
		}
	}
}

func (bState *battleState) createCorpses(u *unit) {
	steps := 18
	stepAngle := 10
	rotation := float32(rand.Intn(steps) * stepAngle)
	currentCorpse := corpse{
		X:          u.X,
		Y:          u.Y,
		UnitType:   u.Type,
		DecayTimer: corpseDecayTime,
		Phase:      0,
		Rotation:   rotation,
		Owner:      u.Owner,
	}

	// @todo: ogarnąć jakie powinny być zwłoki
	// coś tam pod spriteBtnBuildAcademy o współrzędnych
	switch currentCorpse.UnitType {
	case unitCow:
		currentCorpse.SkeletonType = 1
	case unitBear:
		currentCorpse.SkeletonType = 2
	default:
		currentCorpse.SkeletonType = 0
	}

	bState.CorpsesList = append(bState.CorpsesList, currentCorpse)
}

func (bState *battleState) canProduceUnit(unitType unitType, bld *building) (bool, uint8) {
	// 1. Czy jest wolne miejsce w budynku?
	if !bld.hasRoom() {
		return false, produceErrNoRoom
	}

	// Ustalamy kto chce wykonać działanie
	ownerState := bState.getPlayerState(bld.Owner)

	if ownerState == nil {
		return false, produceErrInvalidOwner
	}

	// 2. Czy nie przekraczamy odgórnego ograniczenia?
	if ownerState.CurrentPopulation >= maxUnitsPerPlayer {
		return false, produceErrPopulationLimit
	}

	// Pobieramy dane o jednostce do stworzenia
	uStats, ok := unitDefs[unitType]

	if !ok {
		return false, produceErrInvalidType
	}

	// 3. Czy stać gracza?
	if ownerState.Milk < uStats.Cost {
		return false, produceErrMilk
	}

	// 4. Czy jednostka może wyjść z budynku?
	if !bState.Board.hasSpaceAroundBuilding(bld) {
		return false, produceErrNoSpace
	}

	// Udało się, można tworzyć
	return true, produceErrNone
}

func (bState *battleState) cleanupDestroyedBuildings() {
	if bState.LogicTickCounter%1500 != 0 {
		return
	}

	newBuildingsList := make([]*building, 0, len(bState.Buildings))
	for _, bld := range bState.Buildings {
		if bld.Exists {
			newBuildingsList = append(newBuildingsList, bld)
		}
	}

	bState.Buildings = newBuildingsList
}

// tryProduceUnit odpowiada za próbę wytworzenia jednostki.
func (bState *battleState) tryProduceUnit(newUnitType unitType, bld *building) {
	// JUŻ PO WALIDACJI!
	// Bierzemy dane jednostki, nie sprawdzamy, bo już to zrobiliśmy
	// @reminder: jeśli się przebuduje sygnaturę canProduceUnit to handleProductionComman
	// mogłoby dać już staty i oszczędzić, ale też zaciemnić obraz
	uStats := unitDefs[newUnitType]

	// 3. Ustalamy właściciela
	// mamy bld, a on owner więc bez sensu!
	ownerState := bState.getPlayerState(bld.Owner)
	if ownerState == nil {
		// Wypadałoby coś tutaj zrobić, bo to krytyczny błąd
		return
	}

	// 4. Tworzymy jednostkę
	coords, _ := bState.Board.electSpawnTile(bld)
	bState.createUnit(newUnitType, coords, bld)

	// 5. Pobieramy mleko za jednostkę
	ownerState.Milk -= uStats.Cost
}

// spawnUnit wprowadza jednostkę do świata: ID, kafelek, lista, populacja.
// Jest używane przy załadowaniu planszy, stworzeniu w budynku i przemianie w niedźwiedzia.
func (bState *battleState) spawnUnit(unitType unitType, coords point, owner PlayerID) *unit {
	newUnit := bState.initUnit(unitType, coords.X, coords.Y, bState.NextUnitID)

	bState.NextUnitID++
	newUnit.Owner = owner

	bState.Board.tiles[coords.X][coords.Y].unit = newUnit
	bState.Units = append(bState.Units, newUnit)

	// @reminder: jeżeli nie ma takiego gracza to dostaniemy
	// nil i zwyczajnie nie zwiększymi populacji. Nic się nie psuje.
	if ownerState := bState.getPlayerState(owner); ownerState != nil {
		ownerState.CurrentPopulation++
	}

	return newUnit
}

func (bState *battleState) createUnit(unitType unitType, coords point, bld *building) {
	newUnit := bState.spawnUnit(unitType, coords, bld.Owner)

	newUnit.BelongsTo = bld
	bld.registerUnit(newUnit.ID)
}

// @reminder: to nie powinno przyjmować x,y uint8 a strukturę point.
func (bState *battleState) initUnit(unitType unitType, x, y uint8, newUnitID unitID) *unit {
	newUnit := &unit{}

	newUnit.ID = newUnitID
	newUnit.Exists = true
	newUnit.Type = unitType
	newUnit.X = x
	newUnit.Y = y
	newUnit.AnimationType = animationWalk
	newUnit.Direction = rl.NewVector2(0, 1)
	newUnit.Wounds = make([]wound, 0, maxWoundsCount)
	newUnit.Command = cmdUIdle

	stats, ok := unitDefs[unitType]
	if ok {
		newUnit.SightRange = stats.SightRange
		newUnit.AttackRange = stats.AttackRange
		newUnit.Damage = stats.BaseDamage
		newUnit.Armor = stats.BaseArmor
		newUnit.MaxHP = stats.MaxHP
		newUnit.MaxDelay = stats.MoveDelay
		newUnit.HP = stats.MaxHP
		newUnit.MaxMana = stats.MaxMana
		newUnit.Mana = stats.MaxMana / 2
		newUnit.ManaRegen = stats.BaseManaRegen
	} else {
		log.Printf("OSTRZEŻENIE: Nieznany rodzaj jednostki w init: %d.\n", unitType)
	}

	newUnit.Delay = newUnit.MaxDelay

	return newUnit
}

// Jeszcze nie wiem, jak to opisać - 25.07.2026
func (bState *battleState) resolveTarget(reference targetReference) (*combatTarget, error) {
	switch reference.Kind {
	case targetUnit:
		targetedUnit, ok := bState.getUnitByID(unitID(reference.ID))
		if !ok || !targetedUnit.Exists {
			return nil, fmt.Errorf("jednotka %d do zaatakowania nie istnieje", reference.ID)
		}

		return &combatTarget{unit: targetedUnit}, nil
	case targetBuilding:
		targetedBld, ok := bState.getBuildingByID(buildingID(reference.ID))
		if !ok || !targetedBld.Exists {
			return nil, fmt.Errorf("budynek %d do zaatakowania nie istnieje", reference.ID)
		}

		return &combatTarget{building: targetedBld}, nil
	case targetTile:
		if reference.Position.X >= boardMaxX || reference.Position.Y >= boardMaxY {
			return nil, fmt.Errorf("pole poza planszą")
		}

		targetedTile := &bState.Board.tiles[reference.Position.X][reference.Position.Y]

		return &combatTarget{tile: targetedTile}, nil
	case targetNone:
		return nil, fmt.Errorf("nieprawidłowy cel ataku (targetNone)")
	default:
		return nil, fmt.Errorf("nieprawidłowy cel ataku (default)")
	}
}

// @reminder: @todo: miłoby było zrobić lepsze sprawdzenie.
// Teraz nawet osamotniona krowa zwróci `prawda`, a tak się nie da wygrać.
func (bState *battleState) playerStillAlive() bool {
	if bState.HumanPlayerState.CurrentPopulation > 0 {
		return true
	}

	if bState.HumanPlayerState.CurrentBuildings > 0 {
		return true
	}

	return false
}

func (bState *battleState) enemyEliminated() bool {
	if bState.AIEnemyState.CurrentPopulation > 0 {
		return false
	}

	if bState.AIEnemyState.CurrentBuildings > 0 {
		return false
	}

	return true
}

// checkRescue sprawdza, czy udało się wyznaczoną jednostkę.
// @remidner: sprawdziłem i wszystkie przypadki są poprawnie obsługiwane 27.12.2026
func (bState *battleState) checkRescue() {
	// Czy mapa nie zawiera błędu:
	// @reminder: sprawdziłem i działa poprawnie
	if bState.CampaignData.RescueUnitID == 0 {
		fmt.Println("BŁĄD MAPY: na planszy nie wyzanczono jednostki do uratowania! Nie ma kogo odprowadzić do Z.")
	}

	// Cel do uratowania
	rescueTarget, ok := bState.getUnitByID(bState.CampaignData.RescueUnitID)

	// @reminder: sprawdziłem i działa poprawnie
	if !ok || !rescueTarget.isAlive() {
		finishBattle(bState, outcomeDefeat, "Porwany został zabity! Ponieśliśmy porażkę.")

		return
	}

	// Czy porwany dotarł do punktu zwycięstwa
	// @reminder: sprawdziłem i działa
	rescued := point{rescueTarget.X, rescueTarget.Y} == bState.CampaignData.VictoryPoint && rescueTarget.Owner == bState.PlayerID

	switch {
	case rescued: // @reminder: sprawdziłem i działa
		finishBattle(bState, outcomeVictory, "Uratowano!")

	case !bState.playerStillAlive(): // @reminder: sprawdziłem i działa
		finishBattle(bState, outcomeDefeat, "Porażka!")

	}
}

func (bState *battleState) resolveDeaths() {
	for _, u := range bState.Units {
		if !u.Exists || u.HP > 0 {
			continue
		}

		u.Exists = false
		bState.decreasePopulation(u.Owner)
		occupiedTile := &bState.Board.tiles[u.X][u.Y]

		if occupiedTile.unit == u {
			occupiedTile.unit = nil
		}

		bState.createCorpses(u)
		u.unregisterFromBuilding()
	}
}

// tworzy widza obserwującego dane miejsce przez jakiś czas. Ponowne rzucenie w tym samym miejscu
// nie przedłuża życia a tworzy nowego. Używam wyłącznie przy spellMagicSight.
func (bState *battleState) addSightSource(owner PlayerID, position point) {
	watcher := sightSource{owner: owner, position: position, createdTick: bState.LogicTickCounter}
	bState.sightSource = append(bState.sightSource, &watcher)
}

// updateSightSources jest z definicji poukładanym wycinskiem, rośnie od najstarszych do najnowszych widzów.
// Dzięki temu widzowie o najniższym indeksie to pierwsi kandydaci do usunięcia, bo przestały być czynne.
func (bState *battleState) updateSightSources() {
	for len(bState.sightSource) > 0 { // jeżeli nie ma żadnego widza to nic nie robimy!
		isActive := bState.LogicTickCounter-bState.sightSource[0].createdTick < spellMagicSightTime

		if isActive {
			// po natrafieniu na czynnego widza możemy wyjść, bo reszta też taka już będzie
			return
		}

		bState.sightSource = bState.sightSource[1:]
	}
}
