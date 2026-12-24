// Package model holds shared Daily Reader types.
package model

import "time"

const (
	EinkWidth  = 1404
	EinkHeight = 1872
)

// Category is a homepage / feed grouping.
type Category struct {
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	Slug    string `json:"slug"`
	Sort    int    `json:"sort"`
	Builtin bool   `json:"builtin"`
	Icon    string `json:"icon"`
}

const (
	// HomePinLimit is how many feed categories can sit on the homepage bar
	// besides À la une and Plus.
	HomePinLimit = 6
)

// HomeButton is one homepage category control.
type HomeButton struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Icon  string `json:"icon,omitempty"`
}

// MoreItem is one row on the Plus page.
type MoreItem struct {
	Category
	Label      string `json:"label"`
	Pinned     bool   `json:"pinned"`
	PinEnabled bool   `json:"pinEnabled"`
}

// Feed is an RSS/Atom source.
type Feed struct {
	Importance   int        `json:"importance"`
	ID           int64      `json:"id"`
	CategoryID   int64      `json:"categoryId"`
	Category     string     `json:"category,omitempty"`
	Title        string     `json:"title"`
	URL          string     `json:"url"`
	Enabled      bool       `json:"enabled"`
	ETag         string     `json:"etag,omitempty"`
	LastModified string     `json:"lastModified,omitempty"`
	LastPoll     *time.Time `json:"lastPoll,omitempty"`
	LastError    string     `json:"lastError,omitempty"`
}

// Article is a stored news item.
type Article struct {
	ID            int64      `json:"id"`
	FeedID        int64      `json:"feedId"`
	FeedTitle     string     `json:"feedTitle,omitempty"`
	CategoryID    int64      `json:"categoryId"`
	Category      string     `json:"category,omitempty"`
	GUID          string     `json:"guid"`
	URL           string     `json:"url"`
	Title         string     `json:"title"`
	Author        string     `json:"author,omitempty"`
	PublishedAt   *time.Time `json:"publishedAt,omitempty"`
	Summary       string     `json:"summary,omitempty"`
	Synopsis      string     `json:"synopsis,omitempty"`
	ContentHTML   string     `json:"contentHtml,omitempty"`
	ContentText   string     `json:"contentText,omitempty"`
	ImagePath     string     `json:"imagePath,omitempty"`
	ImageURL      string     `json:"imageUrl,omitempty"`
	ExtractStatus string     `json:"extractStatus"`
	WordCount     int        `json:"wordCount"`
	ReadMinutes   int        `json:"readMinutes"`
	HomepageHide  bool       `json:"homepageHide"`
	Unread        bool       `json:"unread"`
}

// Team is a favorite sports club.
type Team struct {
	ID     int64  `json:"id"`
	League string `json:"league"`
	ESPNID string `json:"espnId"`
	Name   string `json:"name"`
	Abbrev string `json:"abbrev"`
	Sort   int    `json:"sort"`
}

// Game is a cached ESPN game for a favorite team.
type Game struct {
	ID        int64      `json:"id"`
	TeamID    int64      `json:"teamId"`
	TeamName  string     `json:"teamName,omitempty"`
	Opponent  string     `json:"opponent"`
	StartAt   *time.Time `json:"startAt,omitempty"`
	Status    string     `json:"status"`
	TeamScore string     `json:"teamScore,omitempty"`
	OppScore  string     `json:"oppScore,omitempty"`
	FetchedAt time.Time  `json:"fetchedAt"`
}

// Device is a registered tablet.
type Device struct {
	ID            string     `json:"id"`
	Name          string     `json:"name"`
	Model         string     `json:"model,omitempty"`
	Firmware      string     `json:"firmware,omitempty"`
	AgentVersion  string     `json:"agentVersion,omitempty"`
	PairedAt      *time.Time `json:"pairedAt,omitempty"`
	LastSeenAt    *time.Time `json:"lastSeenAt,omitempty"`
	LastSuccessAt *time.Time `json:"lastSuccessAt,omitempty"`
	LastFailureAt *time.Time `json:"lastFailureAt,omitempty"`
	LastBattery   *int       `json:"lastBattery,omitempty"`
	LastWifi      string     `json:"lastWifi,omitempty"`
	LastImageHash string     `json:"lastImageHash,omitempty"`
	RevokedAt     *time.Time `json:"revokedAt,omitempty"`
	Pending       bool       `json:"pending"`
}

// DeviceLog is one refresh / pairing event.
type DeviceLog struct {
	ID         int64     `json:"id"`
	DeviceID   string    `json:"deviceId"`
	DeviceName string    `json:"deviceName,omitempty"`
	At         time.Time `json:"at"`
	ReceivedAt time.Time `json:"receivedAt"`
	Slot       string    `json:"slot"`
	Result     string    `json:"result"`
	Stage      string    `json:"stage"`
	Error      string    `json:"error,omitempty"`
	ImageHash  string    `json:"imageHash,omitempty"`
	Battery    *int      `json:"battery,omitempty"`
	Wifi       string    `json:"wifi,omitempty"`
	DurationMs int       `json:"durationMs,omitempty"`
	Detail     string    `json:"detail,omitempty"`
}

// Settings is the editable dashboard / reader configuration.
type Settings struct {
	Language       string   `json:"language"`
	WeatherLat     float64  `json:"weatherLat"`
	WeatherLon     float64  `json:"weatherLon"`
	WeatherLabel   string   `json:"weatherLabel"`
	Timezone       string   `json:"timezone"`
	SuspendSlots   []string `json:"suspendSlots"`
	CalendarURLs   []string `json:"calendarUrls"`
	Quotes         []string `json:"quotes"`
	QuotesEnabled  bool     `json:"quotesEnabled"`
	DashboardBands []string `json:"dashboardBands"`
	FontSize       string   `json:"fontSize"`
	HomeCategories []string `json:"homeCategories"`
	FavoriteTeams  []Team   `json:"favoriteTeams"`
}

// Weather is the Open-Meteo snapshot used by suspend + homepage.
type Weather struct {
	Label     string    `json:"label"`
	UpdatedAt time.Time `json:"updatedAt"`
	Current   CurrentWX `json:"current"`
	Morning   DayPart   `json:"morning"`
	Afternoon DayPart   `json:"afternoon"`
	Evening   DayPart   `json:"evening"`
	Hourly    []HourWX  `json:"hourly,omitempty"`
	Daily     []DailyWX `json:"daily"`
	Sunrise   string    `json:"sunrise"`
	Sunset    string    `json:"sunset"`
	Air       AirWX     `json:"air,omitempty"`
	Stale     bool      `json:"stale"`
	Error     string    `json:"error,omitempty"`
}

// CurrentWX is the "now" weather block.
type CurrentWX struct {
	TempC        float64 `json:"tempC"`
	FeelsC       float64 `json:"feelsC"`
	Humidity     int     `json:"humidity"`
	PrecipChance int     `json:"precipChance"`
	PrecipMm     float64 `json:"precipMm"`
	WindKmh      float64 `json:"windKmh"`
	GustKmh      float64 `json:"gustKmh"`
	WindDir      string  `json:"windDir"`
	PressureHPa  float64 `json:"pressureHPa"`
	CloudCover   int     `json:"cloudCover"`
	UVIndex      float64 `json:"uvIndex"`
	Code         int     `json:"code"`
	Icon         string  `json:"icon"`
}

// DayPart is morning / afternoon / evening.
type DayPart struct {
	TempC        float64 `json:"tempC"`
	PrecipChance int     `json:"precipChance"`
	Code         int     `json:"code"`
	Icon         string  `json:"icon"`
}

// HourWX is one upcoming hourly slot.
type HourWX struct {
	Time         string  `json:"time"`
	TempC        float64 `json:"tempC"`
	PrecipChance int     `json:"precipChance"`
	WindKmh      float64 `json:"windKmh"`
	Icon         string  `json:"icon"`
}

// DailyWX is one forecast day.
type DailyWX struct {
	HistoricalHigh *float64 `json:"historicalHigh,omitempty"`
	Date           string   `json:"date"`
	Weekday        string   `json:"weekday"`
	HighC          float64  `json:"highC"`
	LowC           float64  `json:"lowC"`
	PrecipChance   int      `json:"precipChance"`
	PrecipMm       float64  `json:"precipMm"`
	UVIndex        float64  `json:"uvIndex"`
	WindKmh        float64  `json:"windKmh"`
	Sunrise        string   `json:"sunrise,omitempty"`
	Sunset         string   `json:"sunset,omitempty"`
	Code           int      `json:"code"`
	Icon           string   `json:"icon"`
}

// AirWX is Open-Meteo air-quality now.
type AirWX struct {
	AQI   int     `json:"aqi,omitempty"`
	PM25  float64 `json:"pm25,omitempty"`
	PM10  float64 `json:"pm10,omitempty"`
	Label string  `json:"label,omitempty"`
}

// Event is one calendar item.
type Event struct {
	Start  time.Time `json:"start"`
	End    time.Time `json:"end"`
	Title  string    `json:"title"`
	AllDay bool      `json:"allDay"`
}

// Agenda is today + tomorrow events.
type Agenda struct {
	Today    []Event `json:"today"`
	Tomorrow []Event `json:"tomorrow"`
	Stale    bool    `json:"stale"`
	Error    string  `json:"error,omitempty"`
}

// SportsChip is the homepage featured game.
type SportsChip struct {
	Visible  bool   `json:"visible"`
	TeamID   int64  `json:"teamId,omitempty"`
	League   string `json:"league,omitempty"`
	Home     string `json:"home,omitempty"`
	Away     string `json:"away,omitempty"`
	HomeAbbr string `json:"homeAbbr,omitempty"`
	AwayAbbr string `json:"awayAbbr,omitempty"`
	When     string `json:"when,omitempty"`
	Score    string `json:"score,omitempty"`
	Status   string `json:"status,omitempty"`
}

// TeamGame is a game on the team dashboard, with scores in favorite-team order.
type TeamGame struct {
	StartAt       time.Time
	Opponent      string
	OpponentAbbr  string
	OpponentCity  string
	Status        string
	TeamScore     string
	OpponentScore string
	Outcome       string
	Venue         string
	Home          bool
	HomeKnown     bool
	Broadcasts    []string
}

// TeamStanding represents one team's regular-season record.
type TeamStanding struct {
	Abbrev, Name, Division, Conference       string
	Games, Points, Wins, Losses, OTLosses    int
	DivisionRank, WildcardRank               int
	GoalsFor, GoalsAgainst                   int
	Last10Wins, Last10Losses, Last10OTLosses int
}

type TeamLeader struct {
	Name, Category, Value, Detail string
}

type TeamNews struct {
	Title       string
	Summary     string
	Source      string
	URL         string
	PublishedAt time.Time
	ArticleID   int64 // Only set when the article is available in Daily Reader.
}

// TeamPage holds the data needed by the one-page e-ink team dashboard.
type TeamPage struct {
	Team         Team
	Abbrev       string
	Name         string
	Language     string
	Now          time.Time
	Season       int
	Standing     *TeamStanding
	Race         []TeamStanding
	RaceWildcard bool
	LiveOrNext   *TeamGame
	Last         *TeamGame
	Recent       []TeamGame
	PointStreak  int
	Upcoming     []TeamGame
	Leaders      []TeamLeader
	News         []TeamNews
	Stale        bool
	UpdatedAt    time.Time
}

// TeamScreen bundles hit boxes with the exact image from which they were built.
type TeamScreen struct {
	PNG      []byte   `json:"png"`
	Language string   `json:"language"`
	Hits     []HitBox `json:"hits"`
}

// HitBox is a tappable rectangle on a rendered screen.
type HitBox struct {
	ID string `json:"id"`
	X  int    `json:"x"`
	Y  int    `json:"y"`
	W  int    `json:"w"`
	H  int    `json:"h"`
}

// Card is one homepage story.
type Card struct {
	Source      string `json:"source,omitempty"`
	ArticleID   int64  `json:"articleId"`
	Category    string `json:"category"`
	Title       string `json:"title"`
	Synopsis    string `json:"synopsis"`
	ReadMinutes int    `json:"readMinutes"`
	Unread      bool   `json:"unread"`
	ImageURL    string `json:"imageUrl,omitempty"`
	HasImage    bool   `json:"hasImage,omitempty"`
	Hit         HitBox `json:"hit"`
}

// HomePage is the tablet homepage model.
type HomePage struct {
	ServerVersion string       `json:"serverVersion,omitempty"`
	Edition       []int64      `json:"edition,omitempty"`
	Screen        []byte       `json:"screen,omitempty"`
	Page          int          `json:"page"`
	Pages         int          `json:"pages"`
	Category      string       `json:"category"`
	SectionTitle  string       `json:"sectionTitle,omitempty"`
	Language      string       `json:"language,omitempty"`
	ShowStrips    bool         `json:"showStrips"`
	Date          string       `json:"date"`
	Updated       string       `json:"updated"`
	Battery       *int         `json:"battery,omitempty"`
	Weather       Weather      `json:"weather"`
	Sports        SportsChip   `json:"sports"`
	Hero          *Card        `json:"hero,omitempty"`
	Cards         []Card       `json:"cards"`
	Categories    []HitBox     `json:"categories"`
	HomeButtons   []HomeButton `json:"homeButtons,omitempty"`
	Hits          []HitBox     `json:"hits"`
}

// SuspendStory is a short title shown on the sleep dashboard.
type SuspendStory struct {
	Title     string
	Category  string
	ImagePath string
}

// SuspendView is everything needed to draw the sleep dashboard.
type SuspendView struct {
	Now        time.Time
	Timezone   string
	Language   string
	Weather    Weather
	Agenda     Agenda
	ShowAgenda bool
	Quote      string
	ShowQuote  bool
	LastRead   *SuspendStory
	Headlines  []SuspendStory
	Sports     SportsChip
	Battery    *int
	Wifi       string
	UpdatedAt  time.Time
	Stale      bool
}
