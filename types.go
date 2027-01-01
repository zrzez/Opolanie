package main

// types.go

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

// === Typy podstawowe i struktury ===

// inputState to migawka wejścia (mysz i klawiatura) pobierana raz na klatkę w pollInput.
type inputState struct {
	MousePosition              rl.Vector2 // Położenie myszy we współrzędnych urojonych
	IsLeftMouseButtonDown      bool       // Czy lewy przycisk myszy jest wciśnięty
	IsLeftMouseButtonPressed   bool       // Czy lewy przycisk myszy został przyciśnięty
	IsLeftMouseButtonReleased  bool       // Czy lewy przycisk myszy został zwolniony
	IsRightMouseButtonDown     bool       // Czy prawy przycisk myszy jest wciśnięty
	IsRightMouseButtonPressed  bool       // Czy prawy przycisk myszy został przyciśnięty
	IsRightMouseButtonReleased bool       // Czy prawy przycisk myszy został zwolniony
	IsCtrlKeyDown              bool       // Czy ctrl jest przyciśnięty
	IsShiftKeyDown             bool       // Czy shift jest przyciśnięty
	IsMinusKeyPressed          bool       // czy naciśnięto „-” na numerycznej lub zwykłej klawiaturze
	IsPlusOrEqualKeyPressed    bool       // Czy naciśnięto „+” na numerycznej lub „=”
	NumberKeyPressed           [10]bool   // Cyfry 0–9 (grupy kontrolne); indeks = cyfra
	IsStopKeyPressed           bool       // Czy naciśnięto S (zatrzymanie jednostki)
	IsCastKeyPressed           bool       // Czy naciśnięto C (rzucanie czaru)
	IsArrowLeftKeyDown         bool       // Czy strzałka w lewo jest wciśnięta
	IsArrowRightKeyDown        bool       // Czy strzałka w prawo jest wciśnięta
	IsArrowUpKeyDown           bool       // Czy strzałka w górę jest wciśnięta
	IsArrowDownKeyDown         bool       // Czy strzałka w dół jest wciśnięta
	MouseWheelMove             float32    // Obrót kółka myszy w tej klatce (zoom kamery)
}

// mouseState określa stan kursora.
type mouseState uint8

// unitState opisuje usposobienie jednostki.
type unitState int

// unitType opisuje rodzaj jednostki (drwal, krowa itd.)
type unitType uint8

type objectID uint

type (
	unitID     objectID
	buildingID objectID
)

// unitStats to definicja statystyk bazowych dla danego rodzaju jednostki.
type unitStats struct {
	Name string

	// Cechy bojowe
	MaxHP      uint16
	BaseDamage uint16
	BaseArmor  uint16

	// Zasięgi
	SightRange  uint8
	AttackRange uint8

	// Ekonomia i czas
	Cost      uint16
	MoveDelay uint16

	// Mana
	MaxMana       uint16
	BaseManaRegen uint16
}

const (
	stateIdle              unitState = iota // bezczynność
	stateMoving                             // ruch
	stateAttacking                          // napaść
	stateRepairing                          // naprawa
	stateBuilding                           // praca na budowie
	stateGrazing                            // wypasanie, dotyczy tylko krów
	stateCastingSpell                       // rzucanie czarów
	stateWaiting                            // oczekiwanie, jeżeli przytkana jest droga
	stateMilking                            // dojenie krowy
	stateWaitingForMilking                  // krowa czeka grzecznie na dojenie
	stateStealingCow                        // kradzież krowy, tylko dla pastuchów
)

type animationType uint8

const (
	animationIdle animationType = iota
	animationWalk
	animationFight
)

// unit określa pojedynczą jednostkę podczas bitwy.
type unit struct {
	ID     unitID // Unikatowy numer jednostki
	Exists bool   // Czy jednostka nie została jeszcze zabita
	X, Y   uint8  // Współrzędne jednostki
	Name   string // Imię jednostki, dla szczególnych przypadków.
	// @reminder: nie zamieniam X, Y uint8 na strukturę point, bo zmarnowałbym jedynie
	//   miejsce w pamięci.
	Owner        PlayerID        // Kto jest właścicielem. colorRed gracz, inne SI
	Type         unitType        // Rodzaj jednostki (Drwal = unitAxeman itd.)
	HP           uint16          // Bieżący wskaźnik życia
	MaxHP        uint16          // Górna granica wskaźnika życia
	Command      commandType     // Bieżący rozkaz (cmdMove, cmdAttack itd.)
	CurrentSpell spellID         // Jaki czar ma rzucić
	Target       targetReference // Co/kto jest celem
	Approach     point           // pole na którym staniemy, żeby dostać się do celu
	Experience   uint8           // Miara doświadczenia jednostki
	Level        uint8           // Poziom doświadczenia jednostki
	IsSelected   bool            // Określa czy dana jednostka jest wybrana przez gracza
	BelongsTo    *building       // Określa do którego budynku jest przywiązana dana jednostka
	// Dodawalibyśmy jednostkę do określonego budynku i w ten sposób śledzimy
	// kto do kogo przynależy i np. krowy gdzie idą dać się wydoić!
	AllowFriendlyFire bool // Wskaźnik, czy możemy napaść swoich
	// cechy w grze
	SightRange  uint8  // Pole widzenia
	AttackRange uint8  // Zasięg uderzenia
	Damage      uint16 // Obrażenia
	Armor       uint16 // Obrona
	MaxDelay    uint16 // Najwyższe opóźnienie jednostki. Nie rozumiem, co to znaczy
	Mana        uint16 // Miara many jednostki
	MaxMana     uint16 // Górna granica many
	ManaRegen   uint16 // Miara odnowy many
	// Effects     []activeEffect // Wykaz działających efektów
	// przechowywanie mleka przez jednostki
	Udder       uint8   // Dosłownie wymiona
	Wounds      []wound // Wykaz świeżo zadanych ran
	wasAttacked bool    // Wskazuje, czy jednostka została zaatakowana w danym tyknięciu

	// Magiczna tarcza, tylko dla unitPriestess
	hasMagicShield      bool // Wskazuje, czy jednostka jest chroniona magiczną tarczą
	MagicShieldCooldown uint // Wskazuje ile zostało do końca ochrony magiczną tarczą

	// Pola do rysowania jednostki (stare, nieprawidłowe)
	AnimationType    animationType // Rodzaj animacji jednostki: bezczynność, chodzenie, walka (używana do wielu stanów)
	AnimationFrame   int           // Bieżąca klatka ruchu
	AnimationCounter int           // Pomocniczy licznik do zarządzania prędkością rysowania ruchu
	Direction        rl.Vector2    // Kierunek jednostki. (0,1) dla góry

	// Nowe animacje, @reminder: 03.08.2026 tylko dla łucznika w ramach próby.
	AnimStep uint8  // bierzący krok w animacji
	AnimTick uint16 // licznik tyknięć do zmiany kroku
	SpriteID uint16 // grafika do narysowania
	Facing   uint16 // kierunek Direction+1 w którym patrzy jednostka, pewnie wywalę, bo Direction jest podobne

	State          unitState // Obecne usposobienie jednostki (bezczynność, ruch, napaść itd.)
	Delay          uint16    // Bieżące opóźnienie jednostki przy chodzeniu; zarazem zegar klatki animacji.
	actionRecovery uint      // Przerwa do kolejnej czynności na bazie ataku (naprawa, czarowanie itd). Nie blokuje ruchu.
	moveRecovery   uint      // Krótka przerwa po czynności do rozpoczęcia ruchu; niezależna od actionRecovery.
	// ↑↑↑↑ @reminder: w zamyślnie ma to umożliwić lepszą kontrolę nad czasem potrzebny do ataku po ruchu i ruchu po ataku

	// Obieranie ścieżki
	Path          []point // Bieżąca ścieżka
	PathIndex     int     // Bieżący wskaźnik w ścieżce
	RetryAttempts int     // Liczb prób obejścia przeszkody
	LastX, LastY  uint8   // ostatnia pozycja
	NoMoveTicks   int     // liczymy ticki bez zmiany pozycji
}

// Do trzymania wiedzy o odniesionych ranach.
type wound struct {
	Timer    uint    // Jak długo będzie widoczna
	OffsetX  float32 // Przesunięcie w poziomie
	OffsetY  float32 // Przesunięcie w pionie
	IsSevere bool    // Wskaźnik, czy animacja będzie dwuklatkowa
	Scale    float32 // Jak duża rana
	Rotation float32 // kąt pod którym narysujemy ranę
}

// Do trzymania wiedzy o zwłokach.
type corpse struct {
	DecayTimer   uint     // do mierzenia kiedy podmienić teksturę
	Rotation     float32  // kąd pod którym narysujemy zwłoki
	X, Y         uint8    // gdzie poległa jednostka
	UnitType     unitType // jaka to jednostka, ważne dla 2 pierwszych faz rozkładu
	Phase        uint8    // faza rozkładu
	SkeletonType uint8    // wskazuje na rodzaj szkieletu w ostatniej fazie rozkładu
	Alpha        uint8    // do zanikania kości
	Owner        PlayerID
}

// struktura do przedstawiania celu bojowego.
type combatTarget struct {
	unit     *unit
	building *building
	tile     *tile
}

func (ct *combatTarget) isAlive() bool {
	return ct.unit.isAlive() || ct.building.isAlive()
}

func (ct *combatTarget) takeDamage(damage uint16) {
	if ct.unit.isAlive() {
		ct.unit.takeDamage(damage)

		// zaatakowana krowa w oborze przyjmuje obrażenia, obora nie.
		return
	} else if ct.building.isAlive() {
		ct.building.takeDamage(damage)
	}
}

type economyAI struct {
	lastBarnChecked int
}

type militaryAI struct {
	// chwilowo puste
}

type buildingType uint8

type point struct {
	X, Y uint8
}
type buildingStats struct {
	Name          string
	Width, Height uint8  // Wymiary, 3x3, dla palisady 1x1
	Cost          uint16 // Cena w mleku
	MaxHP         uint16 // Górna granica wytrzymałości
	MaxFood       uint8  // Ile jednostek może być przypisanych do budynku
	BaseTextureID uint16 // ID tekstury, 1x1 całość, 3x3 początek ciągu
	SightRange    uint8  // Pole widzenia budynku; btć może będzie użyte przy mgle wojny
	IsPalisade    bool   // Wskaźnik, czy budowla jest palisadą, potrzebna do napraw wrogich palisad
}

type constructionProgress uint8

/*
	Zwykłe budynki zajmują 9 kafelków.
	[0][3][6]
	[1][4][7]
	[2][5][8]

	Mosty i palisady jeden
    [0]
*/
// building określa pojedynczy budynek podczas bitwy.
type building struct {
	AssignedUnits []unitID // Identyfikatory jednostek przypisanych do budynku @todo: sprawdź, czy potrzebne
	// czemu nie wskaźnik?↑↑↑
	OccupiedTiles     []point      // Współrzędne budynku
	MilkingQueue      []unitID     // Wycinek z ID krowami będącymi w kolejce do dojenia w danej oborze
	ID                buildingID   // Unikatowy numer budynku
	HP                uint16       // Bieżący wskaźnik wytrzymałości
	AccumulatedDamage uint16       // Obrażenia przyjęte w jednej turze
	MaxHP             uint16       // Górna granica wskaźnika wytrzymałości
	Exists            bool         // Czy budynek nie został jeszcze zniszczony
	Owner             PlayerID     // Kto jest właścicielem. colorRed gracz, inne SI
	Type              buildingType // Rodzaj budynku (obora = buildingBarn itd.)
	Armor             uint8        // Obrona budynku, zawsze równa 10
	Food              uint8        // Bieżący wskaźnik liczby jednostek w budynku
	MaxFood           uint8        // Górna granica wskaźnika liczby jednostek w budynku;
	// Budowa
	IsUnderConstruction bool                 // Wskazuje, czy budowla jest w trakcie wznoszenia
	ConstructionPhase   constructionProgress // Wskaźnik zaawansowania 0 - początek budowy, 1 - połowa budowy, 2 - zakończona
}

// playerState przedstawia usposobienie gracza.
type playerState struct {
	PlayerID          PlayerID // Identyfikator gracza (colorRed, colorYellow)
	Milk              uint16   // Ilość mleka
	MaxMilk           uint16   // górna granica wskaźnika mleka
	CurrentPopulation uint8    // Do pilnowania liczby jednostek
	CurrentBuildings  uint8    // Do pilnowania liczby budynków
	// Brakuje określenia fazy, potrzebnej do SI
	// Brakuje okre,ślenia górnych granic liczby budynków tudzież jednostek

	knowledge boardKnowledge // to co dany gracz wie o planszy
}

type boardKnowledge struct {
	explored [boardMaxX][boardMaxY]bool     // raz odkryte zostaje na stałe - „wiemy jak wygląda to miejsce”
	visible  [boardMaxX][boardMaxY]bool     // obecnie widoczne - „wiemy co się dzieje”
	seen     [boardMaxX][boardMaxY]seenTile // dokładniejsze wieści o tym co zawierał zobaczyny kafelek
}

// seenTile to pamięć o jednym kafelku: co widzieliśmy po raz ostatni.
// Wartość zerowa = nic nie pamiętamy (o odkryciu decyduje boardKnowledge.explored).
type seenTile struct {
	textureID     uint16       // ostatnio widziana tekstura: teren, grafika budynku
	bldType       buildingType // Bardziej łatanie niż właściwe rozwiązanie, ale buildingNone = brak budynku
	bldOwner      PlayerID     // właściciel budynku; colorNone dla palisad i mostów, dlatego buildingNone potrzebne
	corpsesSprite uint16       // duszek zwłok z chwili ostatniego obserwowania; 0 = brak zwłok
	corpsesOwner  PlayerID     // barwa poległej jednostki, żeby zapamiętane zwłoki nie zmieniały duszka
}

// sightSource struktura używana przy czarodziejskim widzeniu.
type sightSource struct {
	owner       PlayerID
	position    point
	createdTick uint32
}

type (
	commandType uint8
	spellID     uint8
)

// command przechowuje rozkazy dla jednostki lub budynku.
type command struct {
	// ExecutorID - ID konkretnego obiektu, który MA WYKONAĆ rozkaz.
	// Jeśli Category=0, to jest to ID Budynku. Jeśli Category=1, to ID Jednostki.
	ExecutorID objectID

	// === CO? ===
	ActionType commandType // Co ma zostać zrobione (cmdMove, cmdAttack, cmdRepairStructure)

	// == JAKI CZAR @reminder: jeszcze nie wiem, czy tak powinno być!
	Spell spellID

	// === GDZIE / NA KIM? (Cel działania) ===

	Target targetReference

	// === INNE ===
	CreateType   uint8 // Rodzaj obiektu, który stworzymy
	FriendlyFire bool  // Określnik, czy bratobójczy napad
}

// aiState przechowuje usposobienie SI.
type aiState struct {
	// CurrentPhase        int // Bieżące usposobienie SI
	// BuildingIndex       int // Identyfikator budynku jako podmiotu podejmowania decyzji
	// AttackBuildingIndex int // Identyfikator budynku do napadnięcia
	GatherPointX uint8 // Współrzędna x miejsca zbornego
	GatherPointY uint8 // Współrzędna y miejsca zbornego
	PastureX     uint8 // Współrzędna x pastwiska
	PastureY     uint8 // Współrzędna y pastwiska
	// DistanceToEnemy     int // Odległość do wroga
	MilkGenerationRate uint16 // Przyrost mleka
	ActionDelay        uint   // Opóźnienie przed kolejnym działaniem
	// AttackWaveIndex     int // Numer napadu
	// TargetEnemyX        int // Współrzędna x przedmiotu napadu SI
	// TargetEnemyY        int // Współrzędna y przedmiotu napadu SI

	// Coś tam do SI.
	CurrentGoals    []aiGoal
	EconomyManager  *economyAI
	MilitaryManager *militaryAI
}

type aiGoal struct {
	Target   any // budynek, jednostka, pozycja
	Type     aiGoalType
	Priority float32
	Progress float32
}

type aiGoalType int

const (
	goalProduceCows aiGoalType = iota
	goalBuildArmy
	goalAttackEnemy
	goalDefendBase
	goalExpandEconomy
)

// message opisuje wiadomości.
type message struct {
	text      string // Treść wiadomości
	duration  int    // Licznik czasu wyświetlania wiadomości
	soundID   int    // Identyfikator dźwięku do otworzenia
	positionX int    // Współrzędna x wiadomości
	positionY int    // Współrzędna y wiadomości
}

// @todo: @reminder: ownerID to klatka z chwili kliknięcia, nic go nie odświeża.
// Podgląd wroga (selectObjectByClick) wypełnia CurrentSelection, ale nei ustawia IsSelected.
// Problem pojawia się przy skradnięciu wrogiej krowy - na początku jest wroga, w miedzyczasie
// nasza, ale kursor nie reaguje na to, wciąż mamy strzałkę zamiast białego krzyżyka.
// Naprawienie tego to jakaś grubsza sparwa, bo chyba trzeba by zacząć odróżniać zaznaczenie
// od podglądania wrogów i ujednolicenia zbierania świeżych wieści o włąścicielu obiektów.
// Opisuje bieżący przedmiot zaznaczenia.
type selectionState struct {
	ownerID   PlayerID // Identyfikator zaznaczonego przedmiotu (colorRed, colorYellow itd.)
	selection targetReference
}

// controlGroupUnit określa jednostkę w zarządzanym zespole - 02.01.2026 ciekawe co miałem na myśli pisząc to.
// @todo: czy to powód przekazywania rozkazu tylko jednej jednostce w całej drużynie?
type controlGroupUnit struct {
	unitID unitID // Identyfikator jednostki
}

// controlGroup określa zarządzany zespół (przypisany do cyfr od 1 do 0?)
type controlGroup struct {
	units []controlGroupUnit
}

// visibilityState określa stan mgły wojny dla danego kafelka.
type visibilityState int

const (
	visibilityUnexplored visibilityState = iota // niezbadany
	visibilityFog                               // niewidziany
	visibilityVisible                           // widziany
)

// przechowuje kompletną wiedzę o polu (x,y).
type tile struct {
	// --- ZAWARTOŚĆ ---
	unit         *unit
	building     *building
	movementCost float64 // drożność kafelka. Dla A*.
	// --- MGŁA WOJNY ---
	//visibility      visibilityState
	ashIntensity    float32
	currentAshAlpha float32
	textureID       uint16 // ID grafiki np. trawa, droga
	burnElapsed     uint16
	burnOverlayID   uint16
	ashAge          uint16
	ghostDamage     uint16
	x, y            uint8 // współrznędne kafelka
	// Trawa
	isGrazed        bool
	grazedCounter   uint8
	grazedOverlayID uint8
	// Płomień
	isBurning bool
	isBurnt   bool
	// Ścinanie drzew
	// @reminder: być może będzie trzeba przerobić treeCuts z liczby uderzeń na sumę obrażeń.
	treeCuts uint8 // Ile uderzeń drwala do ścięcia drzewa.
	/*
		Śledzimy stan drzewa

		noTree - nie ma drzewa

		treeStraight - stoi normalnie drzewo

		treeLeaning - drzewo zaczyna się przechylać

		treeFalling - drzewo jest przechylone

		treeImpact - drzewo właśnie uderzyło w sąsiedni kafelek, wywołując efekty

		treeFell - drzewo leży i nie zagradza już drogi
	*/
	treeState treeState
	// Popiół
	hasAsh          bool
	ashProcessState uint8
	// duszenie przez pocisk unitMage
	ghostEffect        bool  // do rysowania efektu ducha po trafieniu
	ghostEffectCounter uint8 // do odliczania czasu od pojawienia się efektu`
	// --- WŁAŚCIWOŚCI FIZYCZNE ---
	isWalkable bool // przechodniość kafelka
}

type boardData struct {
	tiles [boardMaxX][boardMaxY]tile
}

type dragContext struct {
	IsActive   bool       // Czy mamy punkt początkowy
	AnchorPos  rl.Vector2 // Punkt początkowy
	CurrentPos rl.Vector2 // Gdzie jest teraz mysz
}

type PlayerID uint8

// battleState przechowuje opis bitwy
// @todo: czemu nazywamy to „battle” skoro powinien przechowywać też dane o całej wyprawie?
type battleState struct {
	// === GRACZE I ZASOBY === //
	PlayerID         PlayerID     // Identyfikator gracza (domyślnie colorRed)
	AIPlayerID       PlayerID     // Identyfikator SI
	HumanPlayerState *playerState // Opis usposobienia gracza
	AIEnemyState     *playerState // Opis usposobienia wroga
	AI               aiState      // Pamięć i usposobienie SI
	CurrentCommands  [2]command   // Rozkazy SI @todo: być może CommandQueue
	CampaignData     campaignData // Zawiera rzeczy związane wyprawą i obecną bitwą

	// === PRZEDMIOTY I JEDNOSTKI NA MAPIE ===
	Units                []*unit        // Żyjące jednostki
	Buildings            []*building    // Działające budynki
	NextUnitID           unitID         // Licznik do tworzenia nowych identyfikatorów dla jednostek
	NextBuildingID       buildingID     // Licznik do tworzenia nowych identyfikatorów dla budynków
	Board                *boardData     // Wszystko co związane z przechowywaniem współrzędnych na planszy
	Projectiles          []*projectile  // Pociski
	HealingShrines       []point        // Wykaz współrzędnych miejsc leczenia
	TransformationPoints []point        // Wykaz współrzędnych miejsc przemiany w niedźwiedzia
	CorpsesList          []corpse       // Służy do wskazywania zwłok wg współrzędnych na potrzeby rysowania
	BurningTilesList     []*tile        // Służy do wskazania kafelków, które zostały podpalone
	FallingTreesList     []*tile        // Służy do wskazania kafelków z upadającymi drzewami
	GhostsList           []*tile        // Służy do wskazywania jednostek z efektem ducha
	sightSource          []*sightSource // Służy do wskazania kafelków z czynnym czarem czarodziejskie widzenie
	// === UI I INTERAKCJA ===
	GameCamera              rl.Camera2D      // Kamera widoku gry
	CurrentSelection        selectionState   // Bieżące zaznaczenie
	ControlGroups           [10]controlGroup // Zarządzane zespoły
	MouseState              mouseState       // Tryb kursora
	DragContext             dragContext      // Przeciąganie
	IsMapDragging           bool
	MapInitialClickPos      rl.Vector2
	CameraTargetOnDragStart rl.Vector2
	// PendingBuildingType     buildingType // Rodzaj budynku do wybudowania - 28.06.2026 raczej się pozbędę tego
	PendingCommand *command // @reminder: jeśli się uda, to ujednolici rozkazy
	UI             uiAssets

	// === Przymioty bitwy ===
	CurrentLevel          uint8           // Numer bieżącego poziomu
	DifficultyLevel       difficultyLevel // Poziom trudności
	GameSpeed             uint16          // Szybkość gry
	IsSinglePlayerGame    bool            // Wskaźnik, czy gra jednoosobowa
	FogOfWarEnabled       bool            // Przełącznik mgły wojny; false = wszystko widoczne (jak dotąd)
	BuildingsProvideSight bool            // false = tylko jednostki odsłaniają (wariant „a”); true = także ukończone budynki (wariant „b”)
	CheatsEnabled         bool            // Wskaźnik, czy oszustwa są dozwolone
	CheatSequenceProgress int             // Do sprawdzania, czy wpisujemy prawidłowe oszustwa
	BattleOutcome         uint8           // Wynik gry ( 0 = trwa, endKillAll, endRescue itd.)
	QuitLevel             bool            // Wskaźnik, czy poziom ma zostać zakończony
	CurrentMessage        message         // Wiadomość wyświetlana na ekranie @todo: częściowo wdrożone, nigdy nie użyte

	// === LICZNIKI I URUCHAMIANIE OBRAZÓW
	GrassGrowthCycle    uint16 // Licznik odrastania trawy oraz innych ogólnych uruchomień
	WaterAnimationFrame uint16 // Wskaźnik falowania wody
	FireAnimationFrame  uint16 // Wskaźnik uruchomienia ognia
	GlobalFrameCounter  uint16 // Ogólny licznik klatek do różnych uruchomień i logiki
	LogicTickCounter    uint32 // Licznik tyknięć logiki
	logicAccumulator    uint16 // Co klatkę += gameSpeedLevels[GameSpeed]

	EnemyCache                map[uint]*enemyCacheEntry
	enemyCacheUpdateTick      uint16
	pathfindingUnitsThisTick  uint16
	enemyCacheUpdatesThisTick uint16
	PathfindingBudget         int
}

type enemyCacheEntry struct {
	NearestEnemyUnit     *unit
	NearestEnemyBuilding *building
	Found                bool
	LastUpdateTick       uint16
	CacheValidFor        uint16
}

// campaignData przechowuje przymioty bieżącej wyprawy
// TODO: czemu nazywamy to „campaign” skoro dotyczy tylko bitwy?
type campaignData struct {
	RescueUnitID unitID // ID jednostki, którą należy uratować. 0 - brak jednostki do uratowania
	VictoryPoint point
	// ↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓ NIESPRAWDZONE, BYĆ MOŻE POTRZEBNE
	CurrentEventID  int    // Licznik zdarzeń (co to w ogóle jest?)
	LevelsMilkLimit uint16 // Wskaźnik Górnej granicy mleka dla wybranej misji
	DecisionType    uint8  // NIE JESTEM PEWIEN: chyba rodzaj strategii SI (boardVillage, boardBattleDyn itd.)
	//  TODO: Ogarnij, czy to nie powinno być w battleState
	GeneratorActive bool // Wskaźnik, czy wytwórstwo jednostek działa
	//  TODO: Ogarnij, czy to nie powinno być w battleState
	EndCondition  uint8 // Rodzaj zadania (endKillAll itd.) TODO: Ogarnij, czy to nie powinno być w battleState
	TargetType    uint8 // Rodzaj celu do uratowania TODO: Ogarnij, czy to nie powinno być w battleState
	RescueTargetX uint8 // Współrzędna x jednostki do uratowania TODO: Ogarnij, czy to nie powinno być w battleState
	RescueTargetY uint8 // Współrzędna y jednostki do uratowania TODO: Ogarnij, czy to nie powinno być w battleState
	LevelNumber   uint8 // Numer poziomu
	NextLevel     uint8 // Numer następnego poziomu (czemu tak, skoro niektóre udrażniają wiele poziomów)
}

// === UI, PRZYCISKI I INNE TAKIE

// Pozwala opisać każdy przycisk wytwórczy.
type buildingAction struct {
	Label        string // @todo: TYMCZASOWE ZAMIAST TEKSTURY; być może zostawimy dla dymków
	IconID       uint16
	UnitType     unitType     // jaki rodzaj jednostki można stworzyć unitCow
	BuildingType buildingType // Jaki rodzaj budynku zamierzamy wybudować
	MinLevel     uint8
}

// === RZECZY ZWIĄZANE Z ŁADOWANIEM MAP ===

// JSON - ładowanie mapy.
type jsonLevelLoader struct {
	drivePath string
}

// Struktury JSON.
type jsonLevel struct {
	Metadata         jsonLevelMetadata    `json:"metadata"`
	AISettings       jsonAISettings       `json:"aiSettings"`
	SpecialLocations jsonSpecialLocations `json:"specialLocations"`
	Terrain          jsonTerrainData      `json:"terrain"`
	Buildings        []jsonBuildingData   `json:"buildings"`
	Units            []jsonUnitData       `json:"units"`
}

type jsonLevelMetadata struct {
	Name         string    `json:"name"`
	LevelNumber  uint8     `json:"levelNumber"`
	DecisionType uint8     `json:"decisionType"`
	EndType      uint8     `json:"endType"`
	TargetType   uint8     `json:"targetType"`
	MaxMilk      uint16    `json:"maxMilk"`
	Generator    bool      `json:"generator"`
	NextLevel    uint8     `json:"nextLevel"`
	StartPos     jsonPoint `json:"startPosition"`
}

type jsonAISettings struct {
	GatherPoint jsonPoint `json:"gatherPoint"`
	Pasture     jsonPoint `json:"pasture"`
}

type jsonSpecialLocations struct {
	HealingShrines       []jsonPoint `json:"healingShrine,omitempty"`
	TransformationPoints []jsonPoint `json:"transformationPoint,omitempty"`
	VictoryPoint         *jsonPoint  `json:"victoryPoint,omitempty"`
	RescueTarget         *jsonPoint  `json:"rescueTarget,omitempty"`
}

type jsonTerrainData struct {
	Width  int        `json:"width"`
	Height int        `json:"height"`
	Tiles  [][]string `json:"tiles"`
}

type jsonBuildingData struct {
	Type     string    `json:"type"`
	Owner    string    `json:"owner"`
	Position jsonPoint `json:"position"`
	HP       int       `json:"hp,omitempty"`
}

type jsonUnitData struct {
	Type     string    `json:"type"`
	Owner    string    `json:"owner"`
	Position jsonPoint `json:"position"`
	Name     string    `json:"special,omitempty"`
	Rescue   bool      `json:"rescue,omitempty"`
}

type jsonPoint struct {
	X uint8 `json:"x"`
	Y uint8 `json:"y"`
}

// === NAKŁADKA DLA UŻYTKOWNIKA

// uiAssets przechowuje tekstury i przyciski związane z nakładką.
type uiAssets struct {
	// Zdefiniowanie 5 fizycznych przycisków na nakładce
	ActionButtons [5]rl.Rectangle

	// Miejsce w którym przechowujemy informację o przyciskach
	// w zależności od zaznaczonego obiektu
	CurrentActions [5]uiAction
}

// opisuje pojedyńcze działanie dostępne pod przyciskiem z nakładki, pomost pomiędzy rysowaniem a logiką.
type uiAction struct {
	IsActive bool       // widoczność
	Label    string     // @todo: tymczasowy napis
	IconID   uint16     // wskaźnik tekstury docelowej
	Cmd      command    // rozkaz do wykonania przez budynek lub jednostkę
	State    mouseState // tryb kursora (budowa, naprawa, celowanie)
}

type button struct {
	Rectangle  rl.Rectangle // Gdzie rysujemy przycisk
	OnClick    func()       // Co się stanie, gdy naciśniemy
	DebugLabel string       // @reminder tymczasowe rozwiązanie, aby móc debugować!
}

type unitDirection uint8

type targetKind uint8

const (
	targetNone targetKind = iota
	targetUnit
	targetBuilding
	targetTile
)

type targetReference struct {
	ID       uint
	Position point
	Kind     targetKind
}
