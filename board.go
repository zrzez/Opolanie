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
			currentTile := &board.Tiles[finalX][finalY]
			bld.OccupiedTiles = append(bld.OccupiedTiles, point{X: finalX, Y: finalY})

			currentTile.Building = bld
			currentTile.IsWalkable = false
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
			currentTile := &board.Tiles[cx][cy]

			// Przez walidację przepuszczamy palisady w budowie
			// Jeśli nil, to nie mamy co robić
			if currentTile.Building == nil {
				continue
			}

			// Jeśli !nil, to isFreeForConstruction gwarantuje, że
			// trafiliśmy na palisadę w budowie i trzeba się jej pozbyć
			// 1. Ustawiamy budynek do usunięcia z listy []*buildings w battleState
			currentTile.Building.Exists = false
			// 2. Wywalamy tenże budynek z planszy
			currentTile.Building = nil
		}
	}
}

func (board *boardData) placeRoad(tileX, tileY uint8) {
	board.Tiles[tileX][tileY].TextureID = spriteRoadStart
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
		board.Tiles[occupiedTile.X][occupiedTile.Y].IsWalkable = false
		// Palisady muszą tworzyc spójną sieć, dlatego trzeba odświeżyć też sąsiednie kafelki
		joinPalisade(occupiedTile.X, occupiedTile.Y, board)

		return

	case buildingBridge:
		occupiedTile := bld.OccupiedTiles[0]
		board.Tiles[occupiedTile.X][occupiedTile.Y].IsWalkable = true
		// Z tego, co rozumiem to mosty budowane przez graczy zawsze mają ten sam wygląd
		board.Tiles[occupiedTile.X][occupiedTile.Y].TextureID = spriteBridge01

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
				board.Tiles[targetX][targetY].TextureID = texID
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
		board.Tiles[occupiedTile.X][occupiedTile.Y].TextureID = spriteBridgeConstruction
	case buildingPalisade:
		occupiedTile := bld.OccupiedTiles[0]
		board.Tiles[occupiedTile.X][occupiedTile.Y].TextureID = spritePalisadeDestroyed
		board.Tiles[occupiedTile.X][occupiedTile.Y].IsWalkable = true
	default:
		occupiedTile := bld.OccupiedTiles[0]

		for offsetY, row := range constructionTemplatePhase01 {
			for offsetX, texID := range row {
				targetX := occupiedTile.X + uint8(offsetX)
				targetY := occupiedTile.Y + uint8(offsetY)
				board.Tiles[targetX][targetY].TextureID = texID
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
			board.Tiles[targetX][targetY].TextureID = texID
		}
	}
}

// Palisady mają wyjątkowy cykl życia: zawsze można je odbudować.
// Dlatego potrzebują osobnej metody. Jedynym sposobem pozbycia się ich jest
// zbudowanie budynku na nich.
func (board *boardData) handlePalisadeDestruction(bld *building) {
	bld.IsUnderConstruction = true
	bld.ConstructionPhase = constructionSite

	occupiedTile := &board.Tiles[bld.OccupiedTiles[0].X][bld.OccupiedTiles[0].Y]
	occupiedTile.TextureID = spritePalisadeDestroyed
	occupiedTile.IsWalkable = true
}

// Usuwa budynek z planszy i wstawia ruiny na to miejsce.
// Nie mylić z usuwaniem z bState.Buildings, bo to osobna sprawa.
func (board *boardData) placeRuins(bld *building) {
	occupiedTile := bld.OccupiedTiles[0]

	for offsetY, row := range ruinsTemplate {
		for offsetX, texID := range row {
			targetX := occupiedTile.X + uint8(offsetX)
			targetY := occupiedTile.Y + uint8(offsetY)

			targetedTile := &board.Tiles[targetX][targetY]

			targetedTile.TextureID = texID
			targetedTile.Building = nil
			targetedTile.IsWalkable = false
		}
	}
}

func (board *boardData) isValidWalkableTile(x, y int8) bool {
	// Ponieważ chodzi o znalezienie wolnego kafelka
	// nie wykluczam jeszcze, że możemy dostać coś >= boardMax
	if x < 0 || x >= int8(boardMaxX) || y < 0 || y >= int8(boardMaxY) {
		return false
	}

	currentTile := &board.Tiles[x][y]

	// Sprawdzamy kafelek jest przechodni i nie ma na nim żadnego obiektu
	return currentTile.IsWalkable && currentTile.Unit == nil && currentTile.Building == nil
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
		if board.Tiles[electedTile.X][electedTile.Y].Unit == nil &&
			board.Tiles[electedTile.X][electedTile.Y].IsWalkable {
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
		if board.Tiles[checkTile.X][checkTile.Y].Unit == nil && board.Tiles[checkTile.X][checkTile.Y].IsWalkable {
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
		isTreeTarget = targetTile.X > 0 && board.Tiles[targetTile.X][targetTile.Y].isTree()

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
				if board.Tiles[coordX][coordY].IsBurning || board.Tiles[coordX][coordY].GhostEffect {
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
func findBestReachableTile(u *unit, validCoords []point, board *boardData) (point, error) {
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
		path := findPath(board, u, u.X, u.Y, coord.X, coord.Y, u.Path)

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
