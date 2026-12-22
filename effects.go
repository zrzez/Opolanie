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
// @todo: Należy powiązać czynność leczenia z animacją
func healingShrine(bState *battleState) {
	if bState.GlobalFrameCounter%4 != 0 {
		return
	}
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
					// @todo: ogarnij, czy w pierwowzorze też tak było
					u.increaseHPUnit(4)
					u.increaseManaUnit(5)

				default:
					u.increaseHPUnit(4)
				}
			}

			if u.Type != unitUnknown && u.MaxMana > 0 && u.Mana < u.MaxMana {
				u.increaseManaUnit(5)
			}
		}
	}
}

func handleMagicShieldEffect(bState *battleState) {
	if bState.GlobalFrameCounter%4 != 0 {
		return
	}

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
	// 15 Hz dla 60 klatek na sekundę, aby zachować zgodność z pierwowzorem
	// @todo: muszę to spowolnić, bo zdecydowanie zbyt szybko działa!
	// 40 nie wydaje się być takie złe.
	if bState.GlobalFrameCounter%4 != 0 {
		return
	}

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

			// Co osiem klatek dodatkowe obrażenia od ognia.
			if bState.GlobalFrameCounter%8 == 0 {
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
		if bState.GlobalFrameCounter%10 == 0 {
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
