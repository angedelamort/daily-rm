// Package i18n holds Daily Reader display strings for English and French.
package i18n

import (
	"strings"
	"time"
)

const (
	EN = "en"
	FR = "fr"
)

// Norm returns "fr" or "en". Empty / unknown values become the default language.
func Norm(lang string) string {
	switch strings.ToLower(strings.TrimSpace(lang)) {
	case FR, "fr-ca", "fr-fr", "fra", "french", "français", "francais":
		return FR
	case EN, "en-ca", "en-us", "en-gb", "eng", "english":
		return EN
	default:
		if lang == "" {
			return Default
		}
		return EN
	}
}

// Default is used when no language has been saved yet.
// French is the default: the reader is French-speaking, weather is Montréal,
// and the requested sample sources are French-language.
const Default = FR

func T(lang, key string) string {
	lang = Norm(lang)
	if m, ok := catalog[lang]; ok {
		if s, ok := m[key]; ok {
			return s
		}
	}
	if s, ok := catalog[EN][key]; ok {
		return s
	}
	return key
}

func Category(lang, slug string) string {
	if s := T(lang, "cat_"+slug); s != "cat_"+slug {
		return s
	}
	return slug
}

// CategoryName localizes a stored English category title such as "Technology".
func CategoryName(lang, name string) string {
	slug := strings.ToLower(strings.TrimSpace(name))
	if slug == "top stories" {
		slug = "top"
	}
	if s := T(lang, "cat_"+slug); s != "cat_"+slug {
		return s
	}
	return name
}

var weekdaysEN = [...]string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"}
var weekdaysFR = [...]string{"dimanche", "lundi", "mardi", "mercredi", "jeudi", "vendredi", "samedi"}
var weekdaysShortEN = [...]string{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"}
var weekdaysShortFR = [...]string{"dim.", "lun.", "mar.", "mer.", "jeu.", "ven.", "sam."}
var monthsEN = [...]string{"January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"}
var monthsFR = [...]string{"janvier", "février", "mars", "avril", "mai", "juin", "juillet", "août", "septembre", "octobre", "novembre", "décembre"}
var monthsShortEN = [...]string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"}
var monthsShortFR = [...]string{"janv.", "févr.", "mars", "avr.", "mai", "juin", "juil.", "août", "sept.", "oct.", "nov.", "déc."}

func WeekdayLong(t time.Time, lang string) string {
	if Norm(lang) == FR {
		return weekdaysFR[t.Weekday()]
	}
	return weekdaysEN[t.Weekday()]
}

func WeekdayShort(t time.Time, lang string) string {
	if Norm(lang) == FR {
		return weekdaysShortFR[t.Weekday()]
	}
	return weekdaysShortEN[t.Weekday()]
}

func MonthLong(t time.Time, lang string) string {
	i := int(t.Month()) - 1
	if i < 0 || i > 11 {
		return t.Month().String()
	}
	if Norm(lang) == FR {
		return monthsFR[i]
	}
	return monthsEN[i]
}

func MonthShort(t time.Time, lang string) string {
	i := int(t.Month()) - 1
	if i < 0 || i > 11 {
		return t.Month().String()
	}
	if Norm(lang) == FR {
		return monthsShortFR[i]
	}
	return monthsShortEN[i]
}

// FormatHomeDate is the homepage header date, e.g. "Tue, Dec 22, 2026".
func FormatHomeDate(t time.Time, lang string) string {
	if Norm(lang) == FR {
		return WeekdayShort(t, lang) + " " + itoa(t.Day()) + " " + MonthShort(t, lang) + " " + itoa(t.Year())
	}
	return WeekdayShort(t, lang) + ", " + MonthShort(t, lang) + " " + itoa(t.Day()) + ", " + itoa(t.Year())
}

// FormatHomeClock is the homepage update time, e.g. "15h02" or "15:02".
func FormatHomeClock(t time.Time, lang string) string {
	if Norm(lang) == FR {
		return fmtHour(t.Hour()) + "h" + fmtMin(t.Minute())
	}
	return t.Format("15:04")
}

func fmtHour(h int) string {
	if h < 10 {
		return "0" + itoa(h)
	}
	return itoa(h)
}

func fmtMin(m int) string {
	if m < 10 {
		return "0" + itoa(m)
	}
	return itoa(m)
}

// FormatLongDate is the suspend header date, e.g. "December 22, 2026".
func FormatLongDate(t time.Time, lang string) string {
	if Norm(lang) == FR {
		return itoa(t.Day()) + " " + MonthLong(t, lang) + " " + itoa(t.Year())
	}
	return MonthLong(t, lang) + " " + itoa(t.Day()) + ", " + itoa(t.Year())
}

// FormatChipDay is a sports-chip date such as "Mon 19:00".
func FormatChipDay(t time.Time, lang string) string {
	return WeekdayShort(t, lang) + " " + t.Format("15:04")
}

func Compass(lang, dir string) string {
	if Norm(lang) != FR {
		return dir
	}
	switch dir {
	case "W":
		return "O"
	case "NW":
		return "NO"
	case "SW":
		return "SO"
	default:
		return dir
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var b [12]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}

var catalog = map[string]map[string]string{
	EN: {
		"app_name":               "Daily Reader",
		"tagline":                "YOUR PERSONAL NEWS HUB",
		"last_updated":           "Last updated",
		"feeds_checked":          "Feeds checked",
		"last_updated_colon":     "Last updated:",
		"feels_like":             "Feels like",
		"morning":                "Morning",
		"afternoon":              "Afternoon",
		"evening":                "Evening",
		"weather_title":          "Weather",
		"hourly":                 "Next hours",
		"week":                   "This week",
		"fortnight":              "14 days",
		"next_six":               "Next six days",
		"second_week":            "Second week",
		"high_trend":             "Forecast highs (°C)",
		"past_high":              "5-year average",
		"humidity":               "Humidity",
		"wind":                   "Wind",
		"gusts":                  "Gusts",
		"pressure":               "Pressure",
		"uv":                     "UV",
		"clouds":                 "Clouds",
		"precip":                 "Precip.",
		"sunrise":                "Sunrise",
		"sunset":                 "Sunset",
		"air_quality":            "Air quality",
		"aqi_good":               "Good",
		"aqi_fair":               "Fair",
		"aqi_moderate":           "Moderate",
		"aqi_poor":               "Poor",
		"aqi_very_poor":          "Very poor",
		"aqi_extreme":            "Extreme",
		"more_title":             "More",
		"more_empty":             "No extra categories.",
		"more_pin_hint":          "Pin up to 6 categories on the home bar. Tap a row to open it.",
		"more_pinned":            "Pinned",
		"more_unpinned":          "Pin",
		"min_read":               "%d min read",
		"home_first":             "First page",
		"home_reload":            "Refresh",
		"home_refreshing":        "Refreshing the news…",
		"settings":               "Settings",
		"today":                  "Today",
		"tomorrow":               "Tomorrow",
		"no_events":              "No events",
		"all_day":                "All day",
		"more_events":            "+%d more",
		"last_read":              "Last read",
		"no_last_read":           "No recent reading",
		"to_read":                "To read",
		"no_headlines":           "No unread stories",
		"stale":                  "stale",
		"back":                   "Back",
		"tonight":                "Tonight",
		"final":                  "Final",
		"live":                   "Live",
		"team_summary":           "Team overview",
		"team_league":            "NHL",
		"team_division":          "Division",
		"team_season":            "Season",
		"team_points":            "Points",
		"team_games":             "GP",
		"team_next":              "NEXT GAME",
		"team_last":              "LAST GAME",
		"team_upcoming":          "Upcoming games",
		"team_recent":            "Last 5 games",
		"team_point_streak":      "%d-game point streak",
		"team_race":              "Playoff race",
		"team_leaders":           "Team leaders",
		"team_record":            "Season record",
		"team_news":              "Team news",
		"team_empty_games":       "No games available",
		"team_empty_data":        "Data unavailable",
		"team_empty_news":        "No recent team news",
		"team_wins":              "Wins",
		"team_goals":             "Goals",
		"team_assists":           "Assists",
		"team_goals_short":       "G",
		"team_assists_short":     "A",
		"team_saves":             "save pct.",
		"team_win":               "Win",
		"team_loss":              "Loss",
		"team_w":                 "W",
		"team_l":                 "L",
		"team_ot":                "OT",
		"team_so":                "SO",
		"team_home":              "Home",
		"team_away":              "Away",
		"team_vs":                "vs",
		"team_at":                "at",
		"team_last10":            "Last 10",
		"team_goals_game":        "Goals / game",
		"team_against_game":      "Goals against / game",
		"team_table_team":        "TEAM",
		"team_table_record":      "RECORD",
		"team_asof":              "NHL data",
		"team_partial":           "Some data may be unavailable or stale",
		"team_eastern":           "East",
		"team_western":           "West",
		"team_atlantic":          "Atlantic",
		"team_metropolitan":      "Metropolitan",
		"team_central":           "Central",
		"team_pacific":           "Pacific",
		"team_form_legend":       "W = win · L = loss · OT = overtime · SO = shootout",
		"default_quote":          "Small, consistent steps lead to big results.",
		"cat_top":                "Top Stories",
		"cat_technology":         "Technology",
		"cat_science":            "Science",
		"cat_gaming":             "Gaming",
		"cat_sports":             "Sports",
		"cat_world":              "World",
		"cat_business":           "Business",
		"cat_environment":        "Environment",
		"cat_more":               "More",
		"set_title":              "Settings",
		"set_server":             "Server URL",
		"set_pair":               "Pairing code",
		"set_font":               "Font size",
		"set_version":            "Tablet version",
		"set_server_version":     "Server version",
		"set_check":              "Check for update",
		"set_install":            "Install & restart",
		"set_cache":              "Refresh saved screens",
		"set_save":               "Save & connect",
		"set_exit":               "Exit Daily Reader",
		"set_font_sample":        "Article text looks like this.",
		"set_hold_hint":          "Hold Home for 3 seconds to exit.",
		"set_need_setup":         "Set the server URL and pairing code.",
		"set_need_pair":          "This server needs a new pairing code.",
		"set_home_settings":      "Home opens Settings.",
		"set_paired":             "Paired",
		"set_cache_cleared":      "Saved screens refreshed",
		"set_up_to_date":         "Tablet app up to date",
		"set_available":          "Available",
		"set_check_first":        "Check for update first",
		"set_suspend_install":    "Install suspend screen",
		"set_suspend_remove":     "Remove suspend screen",
		"set_suspend_refresh":    "Refresh suspend screen",
		"set_suspend_refreshing": "Refreshing suspend screen…",
		"set_suspend_installed":  "Suspend screen installed",
		"set_suspend_removed":    "Stock sleep screen restored",
		"set_suspend_refreshed":  "Suspend screen updated",
		"set_poweroff":           "Automatic power-off",
		"set_poweroff_on":        "Enabled (save battery)",
		"set_poweroff_off":       "Disabled (stay asleep)",
		"set_poweroff_unknown":   "Unavailable",
		"set_poweroff_disabled":  "Auto power-off disabled. Scheduled refreshes remain active.",
		"set_poweroff_enabled":   "Auto power-off enabled. Scheduled refreshes may be interrupted.",
		"set_book_install":       "Add Daily Reader book",
		"set_book_installed":     "Daily Reader book added to My Files",
		"kb_backspace":           "Backspace",
		"kb_done":                "Done",
		"kb_cancel":              "Cancel",
		"font_small":             "small",
		"font_medium":            "medium",
		"font_large":             "large",
		"conn_title":             "Cannot reach the server",
		"conn_body":              "Check Wi-Fi, that Daily Reader is running, then the server address.",
		"conn_server_down":       "The server is not running, or this address is wrong.",
		"conn_need_pair":         "This tablet is not paired with that server. Open Settings to pair again.",
		"conn_connecting":        "Connecting to the server…",
		"conn_change":            "Change server",
		"conn_no_server":         "No server address yet",
	},
	FR: {
		"app_name":               "Daily Reader",
		"tagline":                "VOTRE FIL D'ACTUALITÉ",
		"last_updated":           "Mis à jour",
		"feeds_checked":          "Flux vérifiés",
		"last_updated_colon":     "Mis à jour :",
		"feels_like":             "Ressenti",
		"morning":                "Matin",
		"afternoon":              "Après-midi",
		"evening":                "Soir",
		"weather_title":          "Météo",
		"hourly":                 "Prochaines heures",
		"week":                   "La semaine",
		"fortnight":              "14 jours",
		"next_six":               "Les six prochains jours",
		"second_week":            "Deuxième semaine",
		"high_trend":             "Maximums prévus (°C)",
		"past_high":              "Moyenne sur 5 ans",
		"humidity":               "Humidité",
		"wind":                   "Vent",
		"gusts":                  "Rafales",
		"pressure":               "Pression",
		"uv":                     "UV",
		"clouds":                 "Nuages",
		"precip":                 "Précip.",
		"sunrise":                "Lever",
		"sunset":                 "Coucher",
		"air_quality":            "Qualité de l'air",
		"aqi_good":               "Bonne",
		"aqi_fair":               "Correcte",
		"aqi_moderate":           "Moyenne",
		"aqi_poor":               "Mauvaise",
		"aqi_very_poor":          "Très mauvaise",
		"aqi_extreme":            "Extrême",
		"more_title":             "Plus",
		"more_empty":             "Aucune autre catégorie.",
		"more_pin_hint":          "Épinglez jusqu’à 6 catégories sur l’accueil. Touchez une ligne pour l’ouvrir.",
		"more_pinned":            "Épinglée",
		"more_unpinned":          "Épingler",
		"min_read":               "%d min de lecture",
		"home_first":             "Début",
		"home_reload":            "Actualiser",
		"home_refreshing":        "Actualisation des nouvelles…",
		"settings":               "Réglages",
		"today":                  "Aujourd'hui",
		"tomorrow":               "Demain",
		"no_events":              "Aucun événement",
		"all_day":                "Toute la journée",
		"more_events":            "+%d de plus",
		"last_read":              "Dernière lecture",
		"no_last_read":           "Aucune lecture récente",
		"to_read":                "À lire",
		"no_headlines":           "Aucun article non lu",
		"stale":                  "périmé",
		"back":                   "Retour",
		"tonight":                "Ce soir",
		"final":                  "Final",
		"live":                   "En direct",
		"team_summary":           "Voir l’équipe",
		"team_league":            "LNH",
		"team_division":          "Division",
		"team_season":            "Saison",
		"team_points":            "Points",
		"team_games":             "MJ",
		"team_next":              "PROCHAIN MATCH",
		"team_last":              "DERNIER MATCH",
		"team_upcoming":          "À l’agenda",
		"team_recent":            "Les 5 derniers matchs",
		"team_point_streak":      "%d matchs de suite avec un point",
		"team_race":              "Course aux séries",
		"team_leaders":           "Meneurs du club",
		"team_record":            "Bilan de saison",
		"team_news":              "Dans l’actualité",
		"team_empty_games":       "Aucun match disponible",
		"team_empty_data":        "Données indisponibles",
		"team_empty_news":        "Aucune nouvelle récente",
		"team_wins":              "Victoires",
		"team_goals":             "Buts",
		"team_assists":           "Passes",
		"team_goals_short":       "B",
		"team_assists_short":     "A",
		"team_saves":             "arrêts",
		"team_win":               "Victoire",
		"team_loss":              "Défaite",
		"team_w":                 "V",
		"team_l":                 "D",
		"team_ot":                "PROL.",
		"team_so":                "FUS.",
		"team_home":              "Domicile",
		"team_away":              "Extérieur",
		"team_vs":                "c.",
		"team_at":                "à",
		"team_last10":            "10 derniers",
		"team_goals_game":        "Buts / match",
		"team_against_game":      "Buts alloués / match",
		"team_table_team":        "ÉQUIPE",
		"team_table_record":      "FICHE",
		"team_asof":              "Données LNH",
		"team_partial":           "Certaines données peuvent être indisponibles ou périmées",
		"team_eastern":           "Est",
		"team_western":           "Ouest",
		"team_atlantic":          "Atlantique",
		"team_metropolitan":      "Métropolitaine",
		"team_central":           "Centrale",
		"team_pacific":           "Pacifique",
		"team_form_legend":       "V = victoire · D = défaite · PROL. = prolongation · FUS. = tirs de barrage",
		"default_quote":          "De petits pas constants mènent à de grands résultats.",
		"cat_top":                "À la une",
		"cat_technology":         "Technologie",
		"cat_science":            "Science",
		"cat_gaming":             "Jeux",
		"cat_sports":             "Sports",
		"cat_world":              "Monde",
		"cat_business":           "Affaires",
		"cat_environment":        "Environnement",
		"cat_more":               "Plus",
		"set_title":              "Réglages",
		"set_server":             "URL du serveur",
		"set_pair":               "Code d'appariement",
		"set_font":               "Taille du texte",
		"set_version":            "Version tablette",
		"set_server_version":     "Version serveur",
		"set_check":              "Vérifier les mises à jour",
		"set_install":            "Installer et redémarrer",
		"set_cache":              "Actualiser les écrans enregistrés",
		"set_save":               "Enregistrer et connecter",
		"set_exit":               "Quitter Daily Reader",
		"set_font_sample":        "Le texte des articles s'affiche ainsi.",
		"set_hold_hint":          "Maintenez Accueil 3 secondes pour quitter.",
		"set_need_setup":         "Indiquez l'URL du serveur et le code d'appariement.",
		"set_need_pair":          "Ce serveur demande un nouveau code d'appariement.",
		"set_home_settings":      "Accueil ouvre les réglages.",
		"set_paired":             "Apparié",
		"set_cache_cleared":      "Écrans enregistrés actualisés",
		"set_up_to_date":         "Application tablette à jour",
		"set_available":          "Disponible",
		"set_check_first":        "Vérifiez d'abord les mises à jour",
		"set_suspend_install":    "Installer l'écran de veille",
		"set_suspend_remove":     "Enlever l'écran de veille",
		"set_suspend_refresh":    "Actualiser l'écran de veille",
		"set_suspend_refreshing": "Actualisation de l'écran de veille…",
		"set_suspend_installed":  "Écran de veille installé",
		"set_suspend_removed":    "Écran de veille d'origine rétabli",
		"set_suspend_refreshed":  "Écran de veille mis à jour",
		"set_poweroff":           "Arrêt automatique",
		"set_poweroff_on":        "Activé (économie de batterie)",
		"set_poweroff_off":       "Désactivé (veille continue)",
		"set_poweroff_unknown":   "Indisponible",
		"set_poweroff_disabled":  "Arrêt désactivé. Les actualisations planifiées restent actives.",
		"set_poweroff_enabled":   "Arrêt activé. Les actualisations planifiées peuvent être interrompues.",
		"set_book_install":       "Ajouter le livre Daily Reader",
		"set_book_installed":     "Livre Daily Reader ajouté dans Mes fichiers",
		"kb_backspace":           "Effacer",
		"kb_done":                "OK",
		"kb_cancel":              "Annuler",
		"font_small":             "petit",
		"font_medium":            "moyen",
		"font_large":             "grand",
		"conn_title":             "Impossible de joindre le serveur",
		"conn_body":              "Vérifiez le Wi-Fi, que Daily Reader est démarré, puis l'adresse du serveur.",
		"conn_server_down":       "Le serveur n'est pas démarré, ou cette adresse est incorrecte.",
		"conn_need_pair":         "Cette tablette n'est pas appariée à ce serveur. Ouvrez Réglages pour l'apparier.",
		"conn_connecting":        "Connexion au serveur…",
		"conn_change":            "Changer le serveur",
		"conn_no_server":         "Aucune adresse de serveur",
	},
}
