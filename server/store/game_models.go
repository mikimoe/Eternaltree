package store

type PlayerRole struct {
	UID            int64  `json:"-"`
	PlayerID       int64  `json:"playerId"`
	Exp            int64  `json:"exp"`
	Sex            int    `json:"sex"`
	RoleName       string `json:"roleName"`
	CurrentDeckID  int    `json:"currentDeckId"`
	Gold           int    `json:"gold"`
	Gem            int    `json:"gem"`
	AP             int    `json:"ap"`
	BP             int    `json:"bp"`
	APRecoverTime  int64  `json:"apRecoverTime"`
	BPRecoverTime  int64  `json:"bpRecoverTime"`
	CurrentIconID  int    `json:"currentIconId"`
	CurrentHeadID  int    `json:"currentHeadId"`
	CurrentTitleID int    `json:"currentTitleId"`
	Introduction   string `json:"introduction"`
	RG             string `json:"rg"`
	TP             int    `json:"tp"`
	TPRecoverTime  int64  `json:"tpRecoverTime"`
	LegendRank     int    `json:"legendRank"`
	LegendRankExp  int    `json:"legendRankExp"`
	RoleCreateTime int64  `json:"roleCreateTime"`
	Op             int    `json:"op"`
	FavoriteChars  []int  `json:"favoriteChars"`
	ShowType       int    `json:"showType"`
	ShowID         int    `json:"showId"`
	ShowSkin       int    `json:"showSkin"`
}

type PlayerTask struct {
	TaskID   int64  `json:"taskId"`
	Status   int    `json:"status"`
	Progress int    `json:"progress"`
	TakeFlag int    `json:"takeFlag"`
}

type PlayerSignin struct {
	DaySignCount    int   `json:"daySignCount"`
	LastSignTime    int64 `json:"lastSignTime"`
	TotalSignCount  int   `json:"totalSignCount"`
}

type GachaRecord struct {
	GachaID  int   `json:"gachaId"`
	CharID   int   `json:"charId"`
	SummonID int   `json:"summonId"`
	Time     int64 `json:"time"`
}

type PlayerMail struct {
	MailID      int64  `json:"mailId"`
	Type        int    `json:"type"`
	Title       string `json:"title"`
	Content     string `json:"content"`
	SendTime    int64  `json:"sendTime"`
	ReadFlag    int    `json:"readFlag"`
	RecvFlag    int    `json:"recvFlag"`
	Attachments string `json:"-"`
}

type PlayerFriend struct {
	FriendUID int64  `json:"friendUid"`
	Remark    string `json:"remark"`
	AddTime   int64  `json:"addTime"`
}

type PlayerExpedition struct {
	ExpeditionID int    `json:"expeditionId"`
	StartTime    int64  `json:"startTime"`
	EndTime      int64  `json:"endTime"`
	CharIDs      []int  `json:"charIds"`
}

type RaidSession struct {
	UID      int64
	RaidType string
	RaidID   int
	Stage    int
	Turn     int
	State    string
	Updated  int64
}

type PlayerCharacter struct {
	CharacterID int   `json:"characterId"`
	Level       int   `json:"level"`
	Exp         int   `json:"exp"`
	Evolution   int   `json:"evolution"`
	GetTime     int64 `json:"getTime"`
	SkinID      int   `json:"skinId"`
	Stage       int   `json:"stage"`
	TrustLevel  int   `json:"trustLevel"`
	Trust       int   `json:"trust"`
	RewardLevel int   `json:"rewardLevel"`
}

type PlayerWeapon struct {
	UniqueID   string `json:"uniqueId"`
	WeaponID   int    `json:"weaponId"`
	Level      int    `json:"level"`
	Exp        int    `json:"exp"`
	Evolution  int    `json:"evolution"`
	SkillLevel int    `json:"skillLevel"`
	GetTime    int64  `json:"getTime"`
}

type PlayerSummon struct {
	UniqueID  string `json:"uniqueId"`
	SummonID  int    `json:"summonId"`
	Evolution int    `json:"evolution"`
	Locked    int    `json:"locked"`
	GetTime   int64  `json:"getTime"`
	Talent    int    `json:"talent"`
}

type PlayerItem struct {
	ItemID int `json:"itemId"`
	Count  int `json:"count"`
}

type PlayerDeck struct {
	DeckID      int    `json:"deckId"`
	MainWeapon  string `json:"mainWeapon"`
	Comment     string `json:"comment"`
	FormationID int    `json:"formationId"`
	TalentID    int    `json:"talentId"`
	Element     int    `json:"element"`
	CharacterIDs []int `json:"characters"`
	SkillIDs     []int `json:"skills"`
	CoreSlots    []any  `json:"cores"`
	SummonSlots  []any  `json:"summons"`
}
