package model

// CategoryIcon is a selectable pictogram with labels in both UI languages.
type CategoryIcon struct {
	ID string `json:"id"`
	EN string `json:"en"`
	FR string `json:"fr"`
}

// CategoryIcons lists the embedded pictograms offered for custom categories.
var CategoryIcons = []CategoryIcon{
	{"rss", "RSS feed", "Flux RSS"},
	{"world", "World", "Monde"},
	{"technology", "Technology", "Technologie"},
	{"ai", "Artificial intelligence", "Intelligence artificielle"},
	{"programming", "Programming", "Programmation"},
	{"cybersecurity", "Cybersecurity", "Cybersécurité"},
	{"science", "Science", "Science"},
	{"astronomy", "Astronomy", "Astronomie"},
	{"environment", "Environment", "Environnement"},
	{"energy", "Energy", "Énergie"},
	{"health", "Health", "Santé"},
	{"politics", "Politics", "Politique"},
	{"local", "Local news", "Actualités locales"},
	{"business", "Business", "Affaires"},
	{"finance", "Finance", "Finance"},
	{"education", "Education", "Éducation"},
	{"history", "History", "Histoire"},
	{"literature", "Books and literature", "Livres et littérature"},
	{"art", "Art and culture", "Art et culture"},
	{"film", "Film and television", "Cinéma et télé"},
	{"music", "Music", "Musique"},
	{"photography", "Photography", "Photographie"},
	{"podcasts", "Podcasts", "Balados"},
	{"gaming", "Gaming", "Jeux"},
	{"sports", "Sports", "Sports"},
	{"travel", "Travel", "Voyages"},
	{"cooking", "Food and cooking", "Cuisine"},
	{"automotive", "Automotive", "Automobile"},
	{"animals", "Animals", "Animaux"},
	{"fashion", "Fashion", "Mode"},
	{"diy", "DIY and making", "Bricolage"},
}

func ValidCategoryIcon(id string) bool {
	for _, icon := range CategoryIcons {
		if icon.ID == id {
			return true
		}
	}
	return false
}

// DefaultCategoryIcon derives the icon for categories created before icon selection.
func DefaultCategoryIcon(slug string) string {
	if ValidCategoryIcon(slug) {
		return slug
	}
	return "rss"
}
