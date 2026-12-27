package main

import "math/rand"

// effects.go

// Funkcja do łączenia dróg/palisad.
func joinPalisade(x, y uint8, board *boardData) {
	applyPalisadeProcessing(x, y, board)
	updateAdjacentPalisades(x, y, board)
}

func updateAdjacentPalisades(x, y uint8, board *boardData) {
	// Góra
	if y > 0 && isPalisade(board.tiles[x][y-1].textureID) && board.tiles[x][y-1].building != nil {
		if !board.tiles[x][y-1].building.IsUnderConstruction {
			applyPalisadeProcessing(x, y-1, board)
		}
	}

	// Dół
	if y < boardMaxY-1 && isPalisade(board.tiles[x][y+1].textureID) && board.tiles[x][y+1].building != nil {
		if !board.tiles[x][y+1].building.IsUnderConstruction {
			applyPalisadeProcessing(x, y+1, board)
		}
	}

	// Prawo
	if x < boardMaxX-1 && isPalisade(board.tiles[x+1][y].textureID) && board.tiles[x+1][y].building != nil {
		if !board.tiles[x+1][y].building.IsUnderConstruction {
			applyPalisadeProcessing(x+1, y, board)
		}
	}

	// Lewo
	if x > 0 && isPalisade(board.tiles[x-1][y].textureID) && board.tiles[x-1][y].building != nil {
		if !board.tiles[x-1][y].building.IsUnderConstruction {
			applyPalisadeProcessing(x-1, y, board)
		}
	}
}

func updateAnimationCounters(bState *battleState) {
	bState.WaterAnimationFrame = (bState.WaterAnimationFrame + 1) % 3
	bState.FireAnimationFrame = (bState.FireAnimationFrame + 1) % 14
	bState.GrassGrowthCycle++
}

// obsługuje efekty na mapie, które zmieniają się w czasie.
func updateWorldTimers(bState *battleState) {
	if bState.GrassGrowthCycle > maxGrassGrowthCounter {
		bState.GrassGrowthCycle = 0

		for y := uint8(1); y < boardMaxY-1; y++ {
			for x := uint8(1); x < boardMaxX-1; x++ {
				currentTile := &bState.Board.tiles[x][y]

				// Zarządzanie efektem odrastania trawy.
				switch currentTile.grazedOverlayID {
				case uint8(spriteGrassStubbed):
					currentTile.grazedOverlayID = uint8(spriteGrassGrazed)
				// Czyli zawsze jest nakładka spriteGrassGrazed i trzeba patrzeć też na IsGrazed
				case uint8(spriteGrassGrazed):
					currentTile.isGrazed = false
				}
			}
		}
	}
}

// healingShrine powinno leczyć i przywracać manę.
// @todo: Wyleczona jednostka sama powinna zejść ze leczącego miejsca!
func healingShrine(bState *battleState) {
	// jeżeli kapliczka może leczyć
	for _, healingSpot := range bState.HealingShrines {
		// Wybieramy kapliczkę
		healingTile := &bState.Board.tiles[healingSpot.X][healingSpot.Y]
		// Sprawdzamy, czy w kapliczce ktoś jest
		if healingTile.unit != nil {
			// bierzemy znalezioną jednostkę
			u := healingTile.unit
			// Sprawdzamy, czy potrzebuje leczenia
			// takie sprawdzenie, to raczej powinno być w tryToHeal, czy cos
			if u.HP != u.MaxHP {
				switch u.Type {
				case unitCow:
					u.increaseHPUnit(1)
				case unitUnknown:
					// Specjalny przypadek ponieważ strzyga
					// zamienia manę na życie
					u.increaseHPUnit(3)
					u.increaseManaUnit(3)

				default:
					u.increaseHPUnit(2)
				}
			}

			if u.Type != unitUnknown && u.MaxMana > 0 && u.Mana < u.MaxMana {
				u.increaseManaUnit(1)
			}
		}
	}
}

// tansformIntoBear odpowiada za przemienienie jednostek w niedźwiedzie
// jeżeli weszły na kafelek „przemiany”. Budowa zbliżona do sprawdzonego
// podejścia z kapliczkami leczniczymi.
func transformIntoBear(bState *battleState) {
	// 0 idziemy przez listę miejsc przemiany na danej mapie
	// b) nie ma wcale (wcześniejsze wyjście?)
	if len(bState.TransformationPoints) == 0 {
		return
	}
	// a) są jakieś
	for _, transformPoint := range bState.TransformationPoints {
		// 1) wybieramy miejsce przemiany
		transformTile := &bState.Board.tiles[transformPoint.X][transformPoint.Y]

		// 2) sprawdzamy, czy ktoś na nim stoi
		// 3b) jeżeli nie albo już niedźwiedź to sprawdzamy następne miejsce
		if !transformTile.unit.isAlive() || transformTile.unit.Type == unitBear {
			continue
		}

		// 3a) jeżeli tak przemieniamy - bezwarunkowe.
		// kasujemy obecną jednostkę ← takie podejście jest ważne, bo pozwala przegrać misję.
		// Jeżeli to „ważna jednostka” to przegra lub straci coś drogiego, ale odnawialnego
		transformee := transformTile.unit
		transformeeOwner := transformee.Owner

		transformee.Exists = false
		bState.decreasePopulation(transformee.Owner)
		transformTile.unit = nil
		transformee.unregisterFromBuilding()

		// tworzymy nowego niedźwiedzia
		bState.spawnUnit(unitBear, point{transformPoint.X, transformPoint.Y}, transformeeOwner)
	}
}

func handleMagicShieldEffect(bState *battleState) {
	for _, currentUnit := range bState.Units {
		if currentUnit.hasMagicShield {
			currentUnit.MagicShieldCooldown--

			if currentUnit.MagicShieldCooldown == 0 {
				currentUnit.hasMagicShield = false
			}
		}
	}
}

func manaRegen(bState *battleState) {
	// Każda żywa jednostka powinna odnowić część many
	for _, currentUnit := range bState.Units {
		currentUnit.increaseManaUnit(currentUnit.ManaRegen)
	}
}

// Odpowiada za zarządzanie logiką płonięcia kafelka.
func burningTileEffect(bState *battleState) {
	for _, burningTile := range bState.BurningTilesList {
		switch {
		// Drzewo pali się inaczej niż trawa.
		case burningTile.isTree():
			burningTile.processTreeFire(bState)

		// Zwyczajny przypadek zapalenia się kafelka.
		case burningTile.isBurning:
			burningTile.processNormalFire()

			if bState.LogicTickCounter%2 == 0 {
				burningTile.applyFireDamage()
			}

		// Jeśli kafelek się już nie pali, to można przejść do zarządzania popiołem
		case burningTile.hasAsh:
			burningTile.processAshDecay()
		}
	}
}

func ghostEffect(bState *battleState) {
	for _, ghostTile := range bState.GhostsList {
		if ghostTile.ghostEffectCounter > 0 {

			ghostTile.ghostEffectCounter--
			// 2. Zadaję obrażenia
			if ghostTile.unit != nil && ghostTile.unit.Exists {
				ghostTile.unit.takeDamage(ghostTile.ghostDamage)
			}
		} else {
			ghostTile.ghostEffect = false
		}
	}
}

// Odpowiada za zarządzanie logiką upadania drzewa, które spłonęło lub zostało ścięte.
func fallingTreeEffect(bState *battleState) {
	for _, currentTile := range bState.FallingTreesList {
		if bState.LogicTickCounter%5 == 0 {
			switch currentTile.treeState {
			case treeStraight:
				currentTile.treeState = treeLeaning

			case treeLeaning:
				// 1. Lekko przechylone, 3 kafelki do narysowania
				if !currentTile.isBurnt {
					currentTile.textureID = spriteDryFallingStump
				} else {
					currentTile.textureID = spriteBurntFallingTreeStump
				}

				currentTile.treeState = treeFalling

			case treeFalling:
				// 2. przechylone 45 stopni, dwa kafelki do narysowania
				if !currentTile.isBurnt {
					currentTile.textureID = spriteDryFallenTreeStump
				} else {
					currentTile.textureID = spriteBurntFallenTreeStump
				}

				currentTile.treeState = treeImpact

			case treeImpact:
				// 3. Upadło, wywołuje określone efekty na sąsiednich kafelkach jeśli
				// Drzewo upada w granicach planszy, żeby móc bezpiecznie wywołać efekty
				// na sąsiednim kafelku
				if currentTile.x-1 > 0 {
					adjacentTile := &bState.Board.tiles[currentTile.x-1][currentTile.y]

					// Obalamy sąsiednie suche drzewo
					if adjacentTile.textureID == spriteDryTreeStump00 {
						adjacentTile.treeFall(bState)
					} else {
						// Lub zadajemy obrażenia
						adjacentTile.applyFallingTreeDamage()
					}
				}

				currentTile.isWalkable = true
				currentTile.treeState = treeFell

			case treeFell:
				// 4. Leży i już nic nie robi
				return

			case noTree:
				panic("noTree nie może być obsługiwane przez fallingTreeEffect")

			default:
				// Upadanie drzew nie może obslugiwać noTree ponieważ jest to stan braku drzewa.
				panic("noTree nie może być obsługiwane przez fallingTreeEffect")
			}
		}
	}
}

func createWound(damage uint16, u *unit) {
	if len(u.Wounds) >= maxWoundsCount {
		return
	}

	offX := float32(rand.Intn(11) - 4)
	offY := float32(rand.Intn(9) - 3)

	isSevere := false
	// @todo zastąp to prostym sprawdzeniem Armor dla ranionej jednostki
	// lub % MaxHP, żeby to było wizualnie czytelniejsze w trakcie bitwy.
	// Za maxhp przemawia, że w damage już jest ukryta poprawka na u.Armor

	var baseScale float32 = 1.0

	if damage > severeDamage && u.isLightType() {
		isSevere = true
		baseScale = 1.1
	}
	// @todo: skala powinna zależeć od ilości obrażeń i tylko dla isSevere

	rotation := rand.Float32() * 120.0
	newWound := wound{
		Timer:    20,
		OffsetX:  offX,
		OffsetY:  offY,
		IsSevere: isSevere,
		Scale:    baseScale,
		Rotation: rotation,
	}

	u.Wounds = append(u.Wounds, newWound)
}

func tryCaptureRescueTarget(bState *battleState) {
	// Jeżeli w wyprawie nie chodzi o odbicie zakładnika to pomijamy
	if bState.CampaignData.EndCondition != endRescue {
		return
	}

	hostage, ok := bState.getUnitByID(bState.CampaignData.RescueUnitID)
	// Jeżeli są jakieś problemy z zakładnikiem lub nie jest niczyj to pomijamy
	if !ok || !hostage.isAlive() || hostage.Owner != colorNone {
		return
	}

	for _, u := range bState.Units {
		// tylko żywe jednostki gracza ludzkiego nas interesują
		if !u.isAlive() || u.Owner != bState.PlayerID {
			continue
		}

		dx := max(u.X, hostage.X) - min(u.X, hostage.X)
		dy := max(u.Y, hostage.Y) - min(u.Y, hostage.Y)

		if max(dx, dy) <= u.SightRange {
			hostage.Owner = bState.PlayerID
			// @reminder: teoretycznie jest możliwe odnalezienie kogoś
			// mając już największą dozwoloną liczbę jednostek, ale taki stan
			// rzeczy się unormuje przy pierwszej śmierci - nie będzie można produkować.
			// Jedyna niedogodność to realokacja bState.Units na coś o większej pojemności.
			bState.HumanPlayerState.CurrentPopulation++
			bState.CurrentMessage.text = "Odnaleziono zakładnika!"
			bState.CurrentMessage.duration = 60

			return
		}
	}
}
