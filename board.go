package main

import (
	"fmt"
	"math"
)

// registerBuilding zapisuje na planszy, które kafelki są zajmowane przez budynek.
// startX, startY to lewy górny róg budynku.
func (board *boardData) registerBuilding(bld *building, startX, startY uint8) error {
	stats, ok := buildingDefs[bld.Type]
	if !ok {
		return fmt.Errorf("nieznany rodzaj budynku %d", bld.Type)
	}

	bld.OccupiedTiles = make([]point, 0, stats.Width*stats.Height)

	for offsetX := range stats.Width {
		for offsetY := range stats.Height {
			finalX, finalY := startX+offsetX, startY+offsetY
			currentTile := &board.tiles[finalX][finalY]
			bld.OccupiedTiles = append(bld.OccupiedTiles, point{X: finalX, Y: finalY})

			currentTile.building = bld
			currentTile.isWalkable = false
		}
	}

	return nil
}

// Czyścimy plac budowy zwykłych budynków ze znisczonych/nieukończonych palisad
func (board *boardData) clearConstructionSite(tileX, tileY uint8, bldStats buildingStats) {
	// Wszystkie kafelki, które będą zajęte przez plac budowy
	for dx := range bldStats.Width {
		for dy := range bldStats.Height {
			cx, cy := tileX+dx, tileY+dy

			// Wybieramy konkretny kafelek do sprawdzenia
			currentTile := &board.tiles[cx][cy]

			// Przez walidację przepuszczamy palisady w budowie
			// Jeśli nil, to nie mamy co robić
			if currentTile.building == nil {
				continue
			}

			// Jeśli !nil, to isFreeForConstruction gwarantuje, że
			// trafiliśmy na palisadę w budowie i trzeba się jej pozbyć
			// 1. Ustawiamy budynek do usunięcia z listy []*buildings w battleState
			currentTile.building.Exists = false
			// 2. Wywalamy tenże budynek z planszy
			currentTile.building = nil
		}
	}
}

func (board *boardData) placeRoad(tileX, tileY uint8) {
	board.tiles[tileX][tileY].textureID = spriteRoadStart
	cx := int(tileX)
	cy := int(tileY)

	refreshRoadTile(cx, cy, board)

	refreshRoadTile(cx+1, cy, board) // prawo
	refreshRoadTile(cx-1, cy, board) // lewo
	refreshRoadTile(cx, cy+1, board) // góra
	refreshRoadTile(cx, cy-1, board) // dół
}

// applyFinishedGraphics nakłada tekstury na kafelki zajmowane przez ukończone budynki.
func (board *boardData) applyFinishedGraphics(bld *building) {
	switch bld.Type {
	case buildingPalisade:
		occupiedTile := bld.OccupiedTiles[0]
		board.tiles[occupiedTile.X][occupiedTile.Y].isWalkable = false
		// Palisady muszą tworzyc spójną sieć, dlatego trzeba odświeżyć też sąsiednie kafelki
		joinPalisade(occupiedTile.X, occupiedTile.Y, board)

		return

	case buildingBridge:
		occupiedTile := bld.OccupiedTiles[0]
		board.tiles[occupiedTile.X][occupiedTile.Y].isWalkable = true
		// Z tego, co rozumiem to mosty budowane przez graczy zawsze mają ten sam wygląd
		board.tiles[occupiedTile.X][occupiedTile.Y].textureID = spriteBridge01

		return

	default:
		// Pobieramy tekstury właściwe dla rodzaju budowy
		template, ok := buildingTemplates[bld.Type]
		if !ok {
			fmt.Printf("Błąd przy próbie zastosowania grafiki ukończonej budowy rodzaju %d!\n", bld.Type)

			return
		}

		// Pobieramy lewy górny kafelek
		occupiedTile := bld.OccupiedTiles[0]

		for offsetY, row := range template {
			for offsetX, texID := range row {
				targetX := occupiedTile.X + uint8(offsetX)
				targetY := occupiedTile.Y + uint8(offsetY)

				// Podmieniamy teksturę na ostateczną
				board.tiles[targetX][targetY].textureID = texID
			}
		}
	}
}

// applyConstructionGraphics nakłada tekstury budowy na kafelki zajmowane przez budowę.
// Metoda ta zakłada, że bld.OccupiedTiles są poprawne dzięki zrobione przez boardData.RegisterBuilding.
func (board *boardData) applyConstructionGraphics(bld *building) {
	// Jest to „mechanicznie” wywoływane przez bState.placeConstructionSite
	// przy każdym zasadzeniu budowy.
	switch bld.Type {
	case buildingBridge:
		occupiedTile := bld.OccupiedTiles[0]
		board.tiles[occupiedTile.X][occupiedTile.Y].textureID = spriteBridgeConstruction
	case buildingPalisade:
		occupiedTile := bld.OccupiedTiles[0]
		board.tiles[occupiedTile.X][occupiedTile.Y].textureID = spritePalisadeDestroyed
		board.tiles[occupiedTile.X][occupiedTile.Y].isWalkable = true
	default:
		occupiedTile := bld.OccupiedTiles[0]

		for offsetY, row := range constructionTemplatePhase01 {
			for offsetX, texID := range row {
				targetX := occupiedTile.X + uint8(offsetX)
				targetY := occupiedTile.Y + uint8(offsetY)
				board.tiles[targetX][targetY].textureID = texID
			}
		}
	}
}

// Nakładamy połowiczne tekstury na budynek, który jest w połowie skończony
func (board *boardData) applyPhase2Graphics(bld *building) {
	// Palisady oraz mosty nie mają wyglądu połowicznego
	if bld.Type == buildingPalisade || bld.Type == buildingBridge {
		return
	}

	// Pobieramy tekstury odpowiednie dla danego rodzaju budynku w budowie
	template, ok := constructionTemplatesPhase02[bld.Type]
	if !ok {
		fmt.Printf("Ten rodzaj budynku nie ma tekstur połowicznych!\n")

		return
	}

	// Pobieramy lewy górny róg placu budowy
	occupiedTile := bld.OccupiedTiles[0]

	// Przechodzimy przez wszystkie wiersze
	for offsetY, row := range template {
		// Przechodzimy przez wszystkie kolumny
		for offsetX, texID := range row {
			// Ustalamy któremu kafelekowi zmienić teksturę
			targetX := occupiedTile.X + uint8(offsetX)
			targetY := occupiedTile.Y + uint8(offsetY)
			// Przypisujemy nową teksturę
			board.tiles[targetX][targetY].textureID = texID
		}
	}
}

// Palisady mają wyjątkowy cykl życia: zawsze można je odbudować.
// Dlatego potrzebują osobnej metody. Jedynym sposobem pozbycia się ich jest
// zbudowanie budynku na nich.
func (board *boardData) handlePalisadeDestruction(bld *building) {
	bld.IsUnderConstruction = true
	bld.ConstructionPhase = constructionSite

	occupiedTile := &board.tiles[bld.OccupiedTiles[0].X][bld.OccupiedTiles[0].Y]
	occupiedTile.textureID = spritePalisadeDestroyed
	occupiedTile.isWalkable = true
}

// Usuwa budynek z planszy i wstawia ruiny na to miejsce.
// Nie mylić z usuwaniem z bState.Buildings, bo to osobna sprawa.
func (board *boardData) placeRuins(bld *building) {
	occupiedTile := bld.OccupiedTiles[0]

	for offsetY, row := range ruinsTemplate {
		for offsetX, texID := range row {
			targetX := occupiedTile.X + uint8(offsetX)
			targetY := occupiedTile.Y + uint8(offsetY)

			targetedTile := &board.tiles[targetX][targetY]

			targetedTile.textureID = texID
			targetedTile.building = nil
			targetedTile.isWalkable = false
		}
	}
}

func (board *boardData) isValidWalkableTile(x, y int8) bool {
	// Ponieważ chodzi o znalezienie wolnego kafelka
	// nie wykluczam jeszcze, że możemy dostać coś >= boardMax
	if x < 0 || x >= int8(boardMaxX) || y < 0 || y >= int8(boardMaxY) {
		return false
	}

	currentTile := &board.tiles[x][y]

	// Sprawdzamy kafelek jest przechodni i nie ma na nim żadnego obiektu
	return currentTile.isWalkable && currentTile.unit == nil && currentTile.building == nil
}

// @reminder: to może być źródłem błędów przy bardziej wymagających przypadkach.
// Pewnie będę musiał to zmienić z globalnego na lokalny wycinek wewnątrz funkcji
var bldNeighboorBuffer = make([]point, 16)

func (board *boardData) bldNeighborCoords(bld *building) []point {
	// 1. Bierzemy lewy górny róg budynku
	occupiedTileX := int(bld.OccupiedTiles[0].X)
	occupiedTileY := int(bld.OccupiedTiles[0].Y)

	// 2. Ponieważ budynki są zawsze 3na3 to
	// z góry znamy potencjalne współrzędne dla sąsiadów
	offsets := [16][2]int{
		{-1, -1},
		{0, -1},
		{1, -1},
		{2, -1},
		{3, -1},
		{3, 0},
		{3, 1},
		{3, 2},
		{3, 3},
		{2, 3},
		{1, 3},
		{0, 3},
		{-1, 3},
		{-1, 2},
		{-1, 1},
		{-1, 0},
	}

	// 3. Tworzymy listę współrzędnych mieszczących się
	//    w planszy
	// var electedCoords []point
	var coordsIndex uint8
	// 4. Sprawdzamy, czy potencjalne wspołrzędne w rzeczywistości
	//    mieszczą się w planszy
	for _, offset := range offsets {
		// Tworzymy potencjalne współrzędne sąsiada
		electedTileX := occupiedTileX + offset[0]
		electedTileY := occupiedTileY + offset[1]

		// czy mamy poprawny X
		if electedTileX >= 0 && electedTileX < int(boardMaxX) &&
			// oraz Y
			electedTileY >= 0 && electedTileY < int(boardMaxY) {
			// Obie współrzędne są poprawnymi współrzędnymi kafelków więc
			// dodajemy do listy prawidłowych współrzędnych
			bldNeighboorBuffer[coordsIndex] = point{
				X: uint8(electedTileX),
				Y: uint8(electedTileY),
			}

			coordsIndex++
		}
	}

	// Stworzyliśmy listę wszystkich sąsiadów budynku
	return bldNeighboorBuffer[:coordsIndex]
}

func (board *boardData) hasFreeTileInList(electedTiles []point) bool {
	for _, electedTile := range electedTiles {
		if board.tiles[electedTile.X][electedTile.Y].unit == nil &&
			board.tiles[electedTile.X][electedTile.Y].isWalkable {
			return true
		}
	}

	return false
}

func (board *boardData) hasSpaceAroundBuilding(bld *building) bool {
	coords := board.bldNeighborCoords(bld)

	return board.hasFreeTileInList(coords)
}

func (board *boardData) getFreeTileInList(electedCoords []point) (point, bool) {
	for _, checkTile := range electedCoords {
		if board.tiles[checkTile.X][checkTile.Y].unit == nil && board.tiles[checkTile.X][checkTile.Y].isWalkable {
			return point{X: checkTile.X, Y: checkTile.Y}, true
		}
	}

	return point{X: 0, Y: 0}, false
}

func (board *boardData) electSpawnTile(bld *building) (point, bool) {
	coords := board.bldNeighborCoords(bld)

	return board.getFreeTileInList(coords)
}

// @reminder: repair używa tego do „odnajdywania drogi”.
// @reminder: build używa tego do „odnajdywania drogi”.
// @reminder: calculateDistanceToTarget używa tego do „odnajdywania drogi”.
func getDistanceToUnit(bldType buildingType, bldTopLeft point, unitX, unitY uint8) uint8 {
	var minX, minY, maxX, maxY uint8

	// Na podstawie rodzaju budynku wybieramy skrajne współrzędne
	switch bldType {
	case buildingBridge, buildingPalisade:
		minX = bldTopLeft.X
		maxX = minX
		minY = bldTopLeft.Y
		maxY = minY
	// Zakładamy, że są tylko budynki jedno- i dziewięciokafelkowe
	// Dlatego w domyślnym przypadku nie wywalam błędu, a obsługuję
	// resztę rodzajów budynku.
	default:
		// Ponieważ zwyczajne budynki mają 9 kafelków wykorzystajmy
		// fakt, że [0] to zawsze najmniejsze X i Y
		// a [8] to zawsze największe X i Y
		minX = bldTopLeft.X
		maxX = minX + 2
		minY = bldTopLeft.Y
		maxY = minY + 2
	}

	var differenceX, differenceY uint8

	if unitX < minX {
		differenceX = minX - unitX
	} else if unitX > maxX {
		differenceX = unitX - maxX
	}
	// Jeśli unitX = minX, to zostawiamy
	// differenceX jako zero

	if unitY < minY {
		differenceY = minY - unitY
	} else if unitY > maxY {
		differenceY = unitY - maxY
	}
	// Jeśli unitY = minY, to zostawiamy
	// differenceY jako zero

	// Zwracamy największą różnicę
	if differenceX > differenceY {
		return differenceX
	}

	return differenceY
}

var validCoordsBuffer = make([]point, 256)

// @reminder: funkcja przyjmuje aż 5 argumentów, więc można by przekazać strukturę z celami zamiast każdy osobno.
//    Nie wiem, czy tak byłoby lepiej dlatego tak nie robię. Może w przyszłości się zdecyduję na zmianę.
// @reminder: mogę użyć combatTarget i odchudzić sygnaturę.
func findTileForAttacking(attacker *unit, targetU *unit, targetBld *building, targetTile *point, board *boardData) ([]point, bool) {
	var rangeAdjustment uint8

	var targetX, targetY uint8

	// Przy ścinaniu drzewa odrzucamy kafelek na które ma spaść drzewo
	var forbiddenX, forbiddenY int8

	var isTreeTarget bool

	// W zależności od tego co jest celem musimy się inaczej przygotować.
	switch {
	case targetBld != nil:
		if targetBld.Type != buildingPalisade && targetBld.Type != buildingBridge {
			rangeAdjustment = 1
		}

		var ok bool

		targetX, targetY, ok = targetBld.getCenter()
		if !ok {
			return nil, ok
		}

	case targetU != nil:
		targetX, targetY = targetU.X, targetU.Y
	case targetTile != nil:
		targetX, targetY = targetTile.X, targetTile.Y
		isTreeTarget = targetTile.X > 0 && board.tiles[targetTile.X][targetTile.Y].isTree()

		if isTreeTarget {
			forbiddenX = int8(targetTile.X - 1)
			forbiddenY = int8(targetTile.Y)
		}

	default:
		// To nigdy nie powinno mieć miejsca!
		return nil, false
	}

	attackRange := attacker.AttackRange + rangeAdjustment

	var coordIndex int // wskazuje miejsce dla odnalezionych współrzędnych

	// Wszelkie możliwe X. Nigdy nie przekroczymy +-120 więc zmiana na int8 jest bezpieczna.
	for coordX := int8(targetX - attackRange); coordX <= int8(targetX+attackRange); coordX++ { //nolint:gosec
		// Wszelkie możliwe Y
		for coordY := int8(targetY - attackRange); coordY <= int8(targetY+attackRange); coordY++ { //nolint:gosec
			// Jeśli to kafelek na które ma spaść drzewo, to je pomijamy
			if isTreeTarget && coordX == forbiddenX && coordY == forbiddenY {
				continue
			}

			// Tutaj sprawdzamy, czy to prawidłowe współrzędne kafelka.
			if board.isValidWalkableTile(coordX, coordY) {
				// Unikamy płonących kafelków.
				// @reminder: być może trzeba będzie unikać też nawiedzonych.
				if board.tiles[coordX][coordY].isBurning || board.tiles[coordX][coordY].ghostEffect {
					continue
				}

				// board.isValidWalkableTile gwarantuje, że 0 <= attackX/Y <= 65. Dlatego zmiana na uint8 jest
				// bezpieczna.                             ↓↓↓↓↓             ↓↓↓↓↓
				validCoordsBuffer[coordIndex] = point{X: uint8(coordX), Y: uint8(coordY)}
				// @reminder: mógłbym użyć zwykłego append, ale chcę „wbić do głowy”, że tutaj nie ma żadnej alokacji!
				coordIndex++
			}
		}
	}

	return validCoordsBuffer[:coordIndex], true
}

// Odpowiada za wybranie kafelka o najkrótszej drodze.
func findBestReachableTile(u *unit, validCoords []point, bState *battleState) (point, error) {
	if u.Type == unitMage {
		if newReachableTile, ok := getClosestOccupiedTile(&point{X: u.X, Y: u.Y}, &validCoords); ok {
			return *newReachableTile, nil
		}

		return point{}, fmt.Errorf("Mag nie ma gdzie się teleportować")
	}

	var bestX, bestY uint8

	minPathLen := math.MaxInt32
	found := false

	for _, coord := range validCoords {
		path := findPath(bState, u, u.X, u.Y, coord.X, coord.Y, u.Path)

		if path != nil && len(path) < minPathLen {
			minPathLen = len(path)
			bestX, bestY = coord.X, coord.Y
			found = true
		}
	}

	if found {
		return point{X: bestX, Y: bestY}, nil
	}

	return point{}, fmt.Errorf("nie ma prawidłowego kafelka")
}

func getClosestOccupiedTile(attackerTile *point, occupiedTiles *[]point) (*point, bool) {
	// @reminder: nie wiem, czy możliwe
	if len(*occupiedTiles) == 0 {
		return nil, false
	}

	closestX, closestY := uint8(0), uint8(0)
	minDist := math.MaxInt

	for _, occupiedTile := range *occupiedTiles {
		dx := int(occupiedTile.X) - int(attackerTile.X)
		dy := int(occupiedTile.Y) - int(attackerTile.Y)

		d := dx*dx + dy*dy

		if d < minDist {
			minDist = d

			closestX = occupiedTile.X
			closestY = occupiedTile.Y
		}
	}

	return &point{X: closestX, Y: closestY}, true
}

// =================
// RZECZY ZWIĄZANE Z MGŁĄ WOJNY
// Być może później przeniosę, ale teraz pasują tutaj doskonale

// see oznacza kafelek jako widziany i zobaczony oraz zapisuje w pamięci jego stan.
// Pilnuje, żeby nie wyjść poza planszę.
func (bK *boardKnowledge) see(p point, board *boardData) {
	if p.X >= boardMaxX || p.Y >= boardMaxY {
		return
	}

	currentTile := &board.tiles[p.X][p.Y]

	bK.visible[p.X][p.Y] = true
	bK.explored[p.X][p.Y] = true

	memory := &bK.seen[p.X][p.Y]
	memory.textureID = currentTile.textureID

	// Podejrzewam, że nie da się inaczej oznaczyć „brak budynku”
	// w strukturze seenTile więc korzystam z bldType = buildingNone
	// do oznaczenia, że niczego tam nie ma. Może kiedyś coś lepszego wymyślę.
	// Całość wzbudza mój niesmak, ale najpierw niech zadziała, później pokręcę nosem.
	if currentTile.building != nil {
		bld := currentTile.building
		memory.bldOwner = bld.Owner
		// Do pewnego etapu budowy nie można odgadnąć, jaki budynek powstanie.
		if bld.IsUnderConstruction && bld.ConstructionPhase < constructionMid {
			memory.bldType = buildingNone
		} else {
			memory.bldType = bld.Type
		}
	} else {
		memory.bldType = buildingNone
		// To może być problematyczne
		// palisady i mosty ↓↓↓↓↓ mają taką barwę domyślnie
		memory.bldOwner = colorNone
	}

	memory.corpsesSprite = 0
	memory.corpsesOwner = colorNone
}

// markSight odsłania zbiór kafelków, próbując osiągnąć kształt O, widzianych przez patrzącego.
func (bK *boardKnowledge) markSight(observerX, observerY, sightRange uint8, board *boardData) {
	firstTileX := observerX - min(observerX, sightRange)
	lastTileX := min(observerX+sightRange, boardMaxX-1)
	firstTileY := observerY - min(observerY, sightRange)
	lastTileY := min(observerY+sightRange, boardMaxY-1)

	squaredSightRange := int(sightRange) * int(sightRange)

	for discoveredTileX := firstTileX; discoveredTileX <= lastTileX; discoveredTileX++ {
		for discoveredTileY := firstTileY; discoveredTileY <= lastTileY; discoveredTileY++ {

			distanceX := int(discoveredTileX) - int(observerX)
			distanceY := int(discoveredTileY) - int(observerY)
			if distanceX*distanceX+distanceY*distanceY > squaredSightRange {
				continue
			}

			bK.see(point{X: discoveredTileX, Y: discoveredTileY}, board)
		}
	}
}

// rememberCorpses tworzy listę zwłok, które widzi gracz.
// Zapamiętujemy ich bieżący stan.
func (bK *boardKnowledge) rememberCorpses(corpses []corpse) {
	for corpseIndex := range corpses {
		corpse := &corpses[corpseIndex]

		if bK.visible[corpse.X][corpse.Y] {
			bK.seen[corpse.X][corpse.Y].corpsesSprite = corpse.spriteID()
			bK.seen[corpse.X][corpse.Y].corpsesOwner = corpse.Owner
		}
	}
}

// reset czyści całą wiedzę gracza. Przydatne przy nowych planszach
func (bK *boardKnowledge) reset() {
	clear(bK.explored[:])
	clear(bK.visible[:])
	clear(bK.seen[:])
}

// stateAt zwraca informację co do widoczności/odkrycia kafelka.
// Obsługuje visbile true explored true, visible false explored true
// visible false explored false oraz panika jeżeli żadne z tych.
func (bK *boardKnowledge) stateAt(p point) visibilityState {
	switch {
	case bK.visible[p.X][p.Y] && bK.explored[p.X][p.Y]: // w zasięgu wzroku
		return visibilityVisible
	case !bK.visible[p.X][p.Y] && bK.explored[p.X][p.Y]: // kiedyś widzieliśmy
		return visibilityFog
	case !bK.visible[p.X][p.Y] && !bK.explored[p.X][p.Y]: // nigdy tam nie byliśmy
		return visibilityUnexplored
	default: // coś poszlo pieruńsko źle z programem
		panic("UWAGA BŁĄD W bK.stateAt(), przypadek NIEMOŻLIWY")
	}
}

// knownBuildingAt zwraca zapamiętany rodzaj i właściciela budynku.
// buildingNone = brak znanego budynku albo plac budowy o nieznanym typie.
func (bK *boardKnowledge) knownBuildingAt(p point) (buildingType, PlayerID) {
	return bK.seen[p.X][p.Y].bldType, bK.seen[p.X][p.Y].bldOwner
}

// clearVisible odpowiada za czyszczenie co tyknięcie informacji
// o tym, co gracz widzi na bieżąco
func (bK *boardKnowledge) clearVisible() {
	clear(bK.visible[:])
}

// updateKnowledge odświeża wiedzę wszystkich graczy o planszy na koniec tyknięcia logiki.
// Uwzględnia wyłączenie mgły wojny.
func (bState *battleState) updateKnowledge() {
	// jeżeli z jakiegoś powodu gracz nie chce mgły, to każde explored jest visible
	if !bState.FogOfWarEnabled {
		for column := range boardMaxX {
			for row := range boardMaxY {
				bState.HumanPlayerState.knowledge.visible[column][row] = true
				bState.HumanPlayerState.knowledge.explored[column][row] = true // @reminder: później nie napisywać żeby nie odkrywać całej planszy
				bState.AIEnemyState.knowledge.visible[column][row] = true
				bState.AIEnemyState.knowledge.explored[column][row] = true // @reminder: później nie napisywać żeby nie odkrywać całej planszy
			}
		}

		return
	}

	bState.HumanPlayerState.refreshKnowledge(bState)
	bState.AIEnemyState.refreshKnowledge(bState)
}

// refreshKnowledge odświeża wiedzę o planszy dla wybranego gracza
func (playerS *playerState) refreshKnowledge(bState *battleState) {
	bK := &playerS.knowledge
	bK.clearVisible()

	for _, u := range bState.Units {
		if u.isAlive() && u.Owner == playerS.PlayerID {
			bK.markSight(u.X, u.Y, u.SightRange, bState.Board)
		}
	}

	if bState.BuildingsProvideSight {
		for _, bld := range bState.Buildings {
			if !bld.Exists || bld.IsUnderConstruction || bld.Owner != playerS.PlayerID {
				continue
			}

			bldCenterX, bldCenterY, ok := bld.getCenter()
			if ok {
				bK.markSight(bldCenterX, bldCenterY, buildingDefs[bld.Type].SightRange, bState.Board)
			}
		}
	}

	for _, watcher := range bState.sightSource {
		if watcher.owner == playerS.PlayerID {
			bK.markSight(watcher.position.X, watcher.position.Y, spellMagicSightRange, bState.Board)
		}
	}

	bK.rememberCorpses(bState.CorpsesList)
}
