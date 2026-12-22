package render

import (
	"fmt"
	"image"
	"image/color"
	"strconv"
	"strings"
	"time"

	"news-reader/i18n"
	"news-reader/model"
)

// DrawTeam renders the favorite team's dashboard at the tablet resolution.
// The returned hit boxes describe only controls that have a local destination.
func DrawTeam(page model.TeamPage, logo image.Image) (*image.Gray, []model.HitBox) {
	img := newCanvas()
	lang := i18n.Norm(page.Language)
	tr := func(key string) string { return i18n.T(lang, key) }
	back := model.HitBox{ID: "back", X: 48, Y: 28, W: 180, H: 62}
	outline(img, image.Rect(back.X, back.Y, back.X+back.W, back.Y+back.H), 2)
	drawCentered(img, image.Rect(back.X, back.Y, back.X+back.W, back.Y+back.H), "‹  "+tr("back"), 27, 'b', ink)
	drawText(img, 250, 70, tr("app_name"), 30, 'b', ink)
	teamRight(img, 1356, 67, strings.ToUpper(i18n.FormatHomeDate(page.Now, lang)), 22, 'b', muted)
	hline(img, 48, 1356, 108, 2)
	hits := []model.HitBox{back}

	brand := image.Rect(48, 120, 228, 280)
	if logo == nil {
		logo = loadAsset("assets/teams/" + page.Abbrev + ".png")
	}
	if !DrawAsset(img, logo, brand) {
		fill(img, image.Rect(61, 137, 215, 269), ink)
		drawCentered(img, image.Rect(61, 137, 215, 269), page.Abbrev, 50, 'b', white)
	}
	name := page.Name
	if name == "" {
		name = page.Abbrev
	}
	nameRight := 1356
	if page.Standing != nil {
		nameRight = 1063
		vline(img, 1080, 146, 258, 1)
		drawCentered(img, image.Rect(1087, 120, 1356, 225), strconv.Itoa(page.Standing.Points), 82, 'b', ink)
		drawCentered(img, image.Rect(1087, 224, 1356, 260), fmt.Sprintf("%s · %d %s", strings.ToUpper(tr("team_points")), page.Standing.Games, tr("team_games")), 22, 'b', muted)
	}
	teamFit(img, 248, 198, nameRight-248, name, 52, 'b', ink)
	identity := tr("team_league")
	if page.Standing != nil {
		identity += "  ·  " + tr("team_division") + " " + teamDivision(page.Standing.Division, lang)
	}
	if page.Season > 0 {
		identity += "  ·  " + teamSeason(page.Season, lang)
	}
	teamFit(img, 248, 244, nameRight-248, identity, 26, 'r', muted)

	drawTeamGames(img, page, lang)
	drawTeamForm(img, page, lang)
	drawTeamRace(img, page, lang)
	drawTeamLeaders(img, page, lang)
	drawTeamAgenda(img, page, lang)
	drawTeamMetrics(img, page, lang)
	hits = append(hits, drawTeamNews(img, page, lang)...)
	return img, hits
}

func teamFit(img *image.Gray, x, y, width int, s string, size int, kind byte, col color.Color) {
	for size > 18 && textWidth(face(size, kind), s) > width {
		size--
	}
	drawWrapped(img, x, y, width, 1, size, size+4, kind, col, s)
}

func teamRight(img *image.Gray, x, y int, s string, size int, kind byte, col color.Color) {
	drawText(img, x-textWidth(face(size, kind), s), y, s, size, kind, col)
}

func teamSection(img *image.Gray, x, end, y int, title, subtitle string) {
	drawText(img, x, y+32, title, 30, 'b', ink)
	if subtitle != "" {
		teamRight(img, end, y+32, subtitle, 21, 'r', muted)
	}
	hline(img, x, end, y+46, 2)
}

func teamDivision(division, lang string) string {
	if division == "" {
		return ""
	}
	return i18n.T(lang, "team_"+strings.ToLower(division))
}

func teamSeason(season int, lang string) string {
	if season < 10000 {
		return i18n.T(lang, "team_season") + " " + strconv.Itoa(season)
	}
	return fmt.Sprintf("%s %d–%02d", i18n.T(lang, "team_season"), season/10000, season%100)
}

func teamDate(t time.Time, lang string) string {
	if lang == i18n.FR {
		return fmt.Sprintf("%d %s", t.Day(), i18n.MonthShort(t, lang))
	}
	return fmt.Sprintf("%s %d", i18n.MonthShort(t, lang), t.Day())
}

func teamTime(t time.Time, lang string) string {
	if lang == i18n.FR {
		return fmt.Sprintf("%d h %02d", t.Hour(), t.Minute())
	}
	return t.Format("15:04")
}

func teamScore(g model.TeamGame) string {
	if g.TeamScore == "" || g.OpponentScore == "" {
		return "—"
	}
	return g.TeamScore + "–" + g.OpponentScore
}

func teamWon(g model.TeamGame) (won, known bool) {
	team, e1 := strconv.Atoi(g.TeamScore)
	opp, e2 := strconv.Atoi(g.OpponentScore)
	return team > opp, e1 == nil && e2 == nil && team != opp
}

func teamOutcome(g model.TeamGame, lang string) string {
	switch g.Outcome {
	case "OT":
		return i18n.T(lang, "team_ot")
	case "SO":
		return i18n.T(lang, "team_so")
	}
	return ""
}

func drawTeamGames(img *image.Gray, p model.TeamPage, lang string) {
	tr := func(k string) string { return i18n.T(lang, k) }
	left := image.Rect(48, 302, 850, 554)
	right := image.Rect(876, 302, 1356, 554)
	outline(img, left, 2)
	fill(img, image.Rect(48, 302, 850, 347), ink)
	label := tr("team_next")
	if p.LiveOrNext != nil && p.LiveOrNext.Status == "live" {
		label = strings.ToUpper(tr("live"))
	}
	drawText(img, 66, 333, label, 22, 'b', white)
	if g := p.LiveOrNext; g != nil {
		date := teamDate(g.StartAt, lang)
		if g.StartAt.Year() == p.Now.Year() && g.StartAt.YearDay() == p.Now.YearDay() {
			date = tr("today")
			if g.StartAt.Hour() >= 17 {
				date = tr("tonight")
			}
		}
		teamRight(img, 832, 333, strings.ToUpper(date), 22, 'b', white)
		drawCentered(img, image.Rect(66, 355, 278, 423), p.Abbrev, 48, 'b', ink)
		drawCentered(img, image.Rect(620, 355, 832, 423), g.OpponentAbbr, 48, 'b', ink)
		value := teamTime(g.StartAt, lang)
		if g.Status == "live" {
			value = teamScore(*g)
		}
		drawCentered(img, image.Rect(280, 351, 618, 427), value, 55, 'b', ink)
		teamName := p.Name
		if p.Abbrev == "MTL" {
			teamName = "Canadiens"
		}
		drawCentered(img, image.Rect(66, 428, 278, 468), strings.Join(wrap(teamName, 22, 'r', 208, 1), " "), 22, 'r', muted)
		drawCentered(img, image.Rect(620, 428, 832, 468), strings.Join(wrap(g.Opponent, 22, 'r', 208, 1), " "), 22, 'r', muted)
		if len(g.Broadcasts) > 0 {
			channels := strings.Join(g.Broadcasts, " · ")
			drawCentered(img, image.Rect(278, 428, 620, 467), strings.Join(wrap(channels, 20, 'b', 332, 1), " "), 20, 'b', muted)
		}
		hline(img, 72, 826, 478, 1)
		place := g.Venue
		if g.HomeKnown && !g.Home && g.OpponentCity != "" {
			place = g.OpponentCity + " · " + place
		}
		if place == "" {
			place = i18n.FormatHomeDate(g.StartAt, lang)
		}
		teamFit(img, 74, 526, 752, place, 25, 'r', ink)
	} else {
		drawCentered(img, image.Rect(48, 347, 850, 554), tr("team_empty_games"), 27, 'r', muted)
	}

	fill(img, right, wash)
	outline(img, right, 2)
	drawText(img, 896, 333, tr("team_last"), 22, 'b', muted)
	if g := p.Last; g != nil {
		teamRight(img, 1336, 333, strings.ToUpper(teamDate(g.StartAt, lang)), 20, 'b', muted)
		drawCentered(img, image.Rect(894, 363, 1000, 430), p.Abbrev, 28, 'b', ink)
		drawCentered(img, image.Rect(997, 345, 1235, 446), teamScore(*g), 68, 'b', ink)
		drawCentered(img, image.Rect(1232, 363, 1340, 430), g.OpponentAbbr, 28, 'b', ink)
		result := tr("final")
		if won, known := teamWon(*g); known {
			result = tr("team_loss")
			if won {
				result = tr("team_win")
			}
		}
		if outcome := teamOutcome(*g, lang); outcome != "" {
			result += " · " + outcome
		}
		drawCentered(img, image.Rect(896, 434, 1336, 486), result, 27, 'b', ink)
		if g.Venue != "" {
			hline(img, 896, 1336, 489, 1)
			drawCentered(img, image.Rect(896, 495, 1336, 543), strings.Join(wrap(g.Venue, 22, 'r', 420, 1), " "), 22, 'r', muted)
		}
	} else {
		drawCentered(img, image.Rect(876, 347, 1356, 554), tr("team_empty_games"), 24, 'r', muted)
	}
}

func drawTeamForm(img *image.Gray, p model.TeamPage, lang string) {
	tr := func(k string) string { return i18n.T(lang, k) }
	drawText(img, 48, 615, tr("team_recent"), 30, 'b', ink)
	if p.PointStreak >= 2 {
		teamRight(img, 1356, 615, fmt.Sprintf(tr("team_point_streak"), p.PointStreak), 23, 'b', muted)
	}
	if len(p.Recent) == 0 {
		drawText(img, 48, 690, tr("team_empty_games"), 25, 'r', muted)
		return
	}
	for i, g := range p.Recent {
		x := 48 + i*264
		outline(img, image.Rect(x, 632, x+252, 743), 1)
		drawText(img, x+13, 661, teamDate(g.StartAt, lang), 19, 'r', muted)
		teamRight(img, x+239, 661, teamOutcome(g, lang), 18, 'b', muted)
		drawText(img, x+13, 716, g.OpponentAbbr, 25, 'b', ink)
		drawCentered(img, image.Rect(x+76, 677, x+189, 728), teamScore(g), 31, 'b', ink)
		if won, known := teamWon(g); known {
			marker := tr("team_l")
			mark := image.Rect(x+194, 680, x+239, 719)
			col := ink
			if won {
				marker = tr("team_w")
				fill(img, mark, ink)
				col = white
			} else {
				outline(img, mark, 2)
			}
			drawCentered(img, mark, marker, 24, 'b', col)
		}
	}
	teamRight(img, 1356, 770, tr("team_form_legend"), 18, 'r', muted)
}

func drawTeamRace(img *image.Gray, p model.TeamPage, lang string) {
	tr := func(k string) string { return i18n.T(lang, k) }
	subtitle := ""
	if p.Standing != nil {
		if p.RaceWildcard {
			subtitle = tr("team_"+strings.ToLower(p.Standing.Conference)) + " · Wild Card"
		} else {
			subtitle = teamDivision(p.Standing.Division, lang)
		}
	}
	teamSection(img, 48, 690, 791, tr("team_race"), subtitle)
	if p.Standing == nil {
		drawText(img, 48, 887, tr("team_empty_data"), 24, 'r', muted)
		return
	}
	s := p.Standing
	rank := fmt.Sprintf("%d. %s", s.DivisionRank, teamDivision(s.Division, lang))
	if lang == i18n.FR {
		rank = fmt.Sprintf("%de %s", s.DivisionRank, teamDivision(s.Division, lang))
	}
	if s.WildcardRank > 0 {
		rank += fmt.Sprintf("  ·  Wild Card %d", s.WildcardRank)
	}
	teamFit(img, 48, 878, 642, rank, 25, 'b', ink)
	drawText(img, 61, 916, tr("team_table_team"), 19, 'b', muted)
	drawCentered(img, image.Rect(386, 887, 454, 922), tr("team_games"), 19, 'b', muted)
	drawCentered(img, image.Rect(481, 887, 551, 922), "PTS", 19, 'b', muted)
	teamRight(img, 679, 916, tr("team_table_record"), 19, 'b', muted)
	hline(img, 48, 690, 923, 1)
	for i, row := range p.Race {
		if i >= 4 {
			break
		}
		y := 926 + i*51
		own := row.Abbrev == p.Abbrev
		kind := byte('r')
		if own {
			kind = 'b'
			fill(img, image.Rect(48, y, 690, y+50), wash)
			fill(img, image.Rect(48, y, 54, y+50), ink)
		}
		rank := row.DivisionRank
		if p.RaceWildcard {
			rank = row.WildcardRank
		}
		name := row.Name
		if name == "" || strings.Contains(name, "New York") {
			name = row.Abbrev
		}
		teamFit(img, 62, y+34, 315, fmt.Sprintf("%d  %s", rank, name), 25, kind, ink)
		drawCentered(img, image.Rect(386, y, 454, y+50), strconv.Itoa(row.Games), 24, 'r', ink)
		drawCentered(img, image.Rect(481, y, 551, y+50), strconv.Itoa(row.Points), 27, 'b', ink)
		teamRight(img, 679, y+33, fmt.Sprintf("%d-%d-%d", row.Wins, row.Losses, row.OTLosses), 23, 'r', ink)
		thick := 1
		if p.RaceWildcard && rank == 2 || !p.RaceWildcard && rank == 3 {
			thick = 3
		}
		hline(img, 48, 690, y+50, thick)
	}
	for _, row := range p.Race {
		if p.RaceWildcard && s.WildcardRank <= 2 && row.WildcardRank == 3 {
			difference := s.Points - row.Points
			if lang == i18n.FR {
				teamFit(img, 48, 1165, 642, fmt.Sprintf("%d pts d’avance sur %s", difference, row.Name), 22, 'b', ink)
			} else {
				teamFit(img, 48, 1165, 642, fmt.Sprintf("%d pts ahead of %s", difference, row.Name), 22, 'b', ink)
			}
			break
		}
	}
}

func drawTeamLeaders(img *image.Gray, p model.TeamPage, lang string) {
	tr := func(k string) string { return i18n.T(lang, k) }
	subtitle := ""
	if p.Season != 0 {
		subtitle = teamSeason(p.Season, lang)
	}
	teamSection(img, 722, 1356, 791, tr("team_leaders"), subtitle)
	if len(p.Leaders) == 0 {
		drawText(img, 722, 887, tr("team_empty_data"), 24, 'r', muted)
		return
	}
	for i, leader := range p.Leaders {
		if i >= 4 {
			break
		}
		y := 850 + i*78
		fill(img, image.Rect(722, y+5, 800, y+65), wash)
		drawCentered(img, image.Rect(722, y+5, 800, y+65), leader.Value, 36, 'b', ink)
		teamFit(img, 817, y+32, 390, leader.Name, 27, 'b', ink)
		drawText(img, 817, y+60, leader.Detail, 21, 'r', muted)
		teamRight(img, 1356, y+35, strings.ToUpper(tr("team_"+leader.Category)), 19, 'b', muted)
		hline(img, 722, 1356, y+75, 1)
	}
}

func drawTeamAgenda(img *image.Gray, p model.TeamPage, lang string) {
	tr := func(k string) string { return i18n.T(lang, k) }
	teamSection(img, 48, 690, 1200, tr("team_upcoming"), "")
	if len(p.Upcoming) == 0 {
		drawText(img, 48, 1300, tr("team_empty_games"), 25, 'r', muted)
		return
	}
	for i, game := range p.Upcoming {
		if i >= 3 {
			break
		}
		y := 1260 + i*55
		drawText(img, 48, y+31, strings.ToUpper(i18n.WeekdayShort(game.StartAt, lang)+" "+strconv.Itoa(game.StartAt.Day())), 22, 'b', muted)
		name := game.Opponent
		if game.HomeKnown {
			if game.OpponentCity != "" {
				name = game.OpponentCity
			}
			name = tr("team_vs") + " " + name
			if !game.Home {
				if game.OpponentCity != "" {
					name = game.OpponentCity
				} else {
					name = game.Opponent
				}
				name = tr("team_at") + " " + name
			}
		}
		teamFit(img, 210, y+32, 304, name, 27, 'b', ink)
		teamRight(img, 690, y+31, teamTime(game.StartAt, lang), 24, 'r', ink)
		hline(img, 48, 690, y+48, 1)
	}
}

func drawTeamMetrics(img *image.Gray, p model.TeamPage, lang string) {
	tr := func(k string) string { return i18n.T(lang, k) }
	teamSection(img, 722, 1356, 1200, tr("team_record"), "")
	if p.Standing == nil {
		drawText(img, 722, 1300, tr("team_empty_data"), 24, 'r', muted)
		return
	}
	s := p.Standing
	avg := func(goals int) string {
		if s.Games == 0 {
			return "—"
		}
		value := fmt.Sprintf("%.2f", float64(goals)/float64(s.Games))
		if lang == i18n.FR {
			value = strings.ReplaceAll(value, ".", ",")
		}
		return value
	}
	metrics := []struct{ value, label string }{
		{fmt.Sprintf("%d–%d–%d", s.Wins, s.Losses, s.OTLosses), tr("team_table_record")},
		{fmt.Sprintf("%d–%d–%d", s.Last10Wins, s.Last10Losses, s.Last10OTLosses), tr("team_last10")},
		{avg(s.GoalsFor), tr("team_goals_game")},
		{avg(s.GoalsAgainst), tr("team_against_game")},
	}
	for i, m := range metrics {
		x := 722 + i%2*323
		y := 1260 + i/2*89
		fill(img, image.Rect(x, y, x+311, y+81), wash)
		drawText(img, x+13, y+40, m.value, 36, 'b', ink)
		teamFit(img, x+13, y+69, 285, m.label, 20, 'r', muted)
	}
}

func drawTeamNews(img *image.Gray, p model.TeamPage, lang string) []model.HitBox {
	tr := func(k string) string { return i18n.T(lang, k) }
	teamSection(img, 48, 1356, 1465, tr("team_news"), "")
	var hits []model.HitBox
	if len(p.News) == 0 {
		drawText(img, 48, 1570, tr("team_empty_news"), 25, 'r', muted)
	}
	for i, news := range p.News {
		if i >= 3 {
			break
		}
		y := 1524 + i*98
		date := ""
		if !news.PublishedAt.IsZero() {
			date = strings.ToUpper(teamDate(news.PublishedAt, lang)) + "  ·  "
		}
		drawText(img, 48, y+24, date+news.Source, 20, 'b', muted)
		lines := drawWrapped(img, 48, y+57, 1258, 2, 27, 29, 'b', ink, news.Title)
		if lines == 1 && news.Summary != "" && !strings.EqualFold(news.Title, news.Summary) {
			drawWrapped(img, 48, y+85, 1258, 1, 20, 24, 'r', muted, news.Summary)
		}
		if news.ArticleID > 0 {
			teamRight(img, 1356, y+64, "›", 35, 'b', ink)
			hits = append(hits, model.HitBox{ID: fmt.Sprintf("article:%d", news.ArticleID), X: 48, Y: y, W: 1308, H: 97})
		}
		hline(img, 48, 1356, y+94, 1)
	}
	footer := tr("team_asof")
	if p.Stale {
		footer += " · " + tr("team_partial")
	} else if !p.UpdatedAt.IsZero() {
		footer += " · " + tr("last_updated") + " " + p.UpdatedAt.In(p.Now.Location()).Format("15:04")
	}
	teamFit(img, 48, 1850, 1308, footer, 20, 'r', muted)
	return hits
}
