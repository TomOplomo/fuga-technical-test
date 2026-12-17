package database

import (
	"fmt"
	"strings"
	"time"
	_ "time/tzdata" // the container may ship without zoneinfo

	"fuga-backend/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// demoPDF is a one-page placeholder CV, built once with the right xref offsets.
var demoPDF = func() []byte {
	objs := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /Contents 4 0 R /Resources << /Font << /F1 5 0 R >> >> >>",
		"",
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>",
	}
	text := "BT /F1 18 Tf 72 770 Td (CV de demonstration) Tj ET"
	objs[3] = fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(text), text)

	var b strings.Builder
	b.WriteString("%PDF-1.4\n")
	offsets := make([]int, len(objs))
	for i, o := range objs {
		offsets[i] = b.Len()
		fmt.Fprintf(&b, "%d 0 obj\n%s\nendobj\n", i+1, o)
	}
	xref := b.Len()
	fmt.Fprintf(&b, "xref\n0 %d\n0000000000 65535 f \n", len(objs)+1)
	for _, off := range offsets {
		fmt.Fprintf(&b, "%010d 00000 n \n", off)
	}
	fmt.Fprintf(&b, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objs)+1, xref)
	return []byte(b.String())
}()

type demoReport struct{ strengths, concerns, experience, availability string }

// seedDemoCandidates adds one candidate per stage so every screen has content.
// Each one is matched by name: it is created once and never overwritten.
// shortcut: dates are relative to the first start, so trials drift into the past; delete the demo rows to refresh them.
func seedDemoCandidates(db *gorm.DB, hrID uuid.UUID) error {
	paris, err := time.LoadLocation("Europe/Paris")
	if err != nil {
		return err
	}
	now := time.Now().In(paris)
	at := func(days, hour, min int) *time.Time {
		t := time.Date(now.Year(), now.Month(), now.Day()+days, hour, min, 0, 0, paris)
		return &t
	}
	day := func(days int) *time.Time { return at(days, 0, 0) }
	soon := now.Add(90 * time.Minute).Truncate(5 * time.Minute) // reminder already sent
	hours := 20

	reports := map[string]demoReport{
		"Chloé": {
			"Très à l'aise avec la clientèle, sourire et répartie. Connaît bien la carte des vins.",
			"Peu d'expérience sur les gros volumes (plus de 150 couverts).",
			"3 ans en brasserie à Lyon, dont 1 an comme chef de rang.",
			"Disponible du mardi au samedi, soirs compris.",
		},
		"Mehdi": {
			"Rigueur sur l'hygiène et les fiches techniques, très bon sur le poste chaud.",
			"Souhaite évoluer vite vers un poste de second : à cadrer dès l'arrivée.",
			"5 ans en cuisine, dont 2 ans en bistronomie.",
			"Disponible tout de suite, 5 jours sur 7.",
		},
		"Léa": {
			"Dynamique, habituée aux coups de feu, bonne mémoire des commandes.",
			"Pas disponible le dimanche.",
			"Extras réguliers en traiteur et en terrasse depuis 2 ans.",
			"Vendredi et samedi soir, environ 20 h par semaine.",
		},
		"Antoine": {
			"Bonne technique de découpe, calme sous pression.",
			"Ponctualité à vérifier : deux retards signalés par une ancienne référence.",
			"CAP cuisine, 18 mois de commis en restaurant traditionnel.",
			"Disponible pour un CDD de 3 mois, midis et soirs.",
		},
		"Sofia": {
			"Excellente présentation, parle anglais et espagnol couramment.",
			"Première expérience en CDI, attentes salariales un peu hautes.",
			"2 ans en hôtellerie, service petit-déjeuner et room service.",
			"Disponible à partir du mois prochain, temps plein.",
		},
		"Yanis": {
			"Autonome, très bon esprit d'équipe, maîtrise la pâtisserie de base.",
			"Trajet long (1 h) : à surveiller pour les fermetures.",
			"4 ans comme commis puis chef de partie.",
			"Temps plein, week-ends compris.",
		},
		"Manon": {
			"Bonne connaissance des cocktails classiques.",
			"Manque d'aisance avec les clients difficiles.",
			"1 an en bar à cocktails.",
			"Soirs uniquement.",
		},
		"Julien": {
			"Très polyvalent, a déjà tenu une plonge et un poste froid.",
			"Aucun point bloquant relevé.",
			"Extras réguliers en restauration collective depuis 3 ans.",
			"Week-ends, environ 20 h par semaine.",
		},
	}

	demo := []models.Candidate{
		{FirstName: "Inès", LastName: "Moreau", Position: models.PositionFloor, ContractType: models.ContractCDI,
			Notes: "Appel du jour : motivée, cherche un poste stable proche de chez elle."},
		{FirstName: "Hugo", LastName: "Lefèvre", Position: models.PositionKitchen, ContractType: models.ContractExtra,
			Notes: "Étudiant en école hôtelière, cherche des extras le week-end.", InterviewAt: at(1, 10, 0)},
		{FirstName: "Chloé", LastName: "Garnier", Position: models.PositionFloor, ContractType: models.ContractCDD,
			Notes: "Recommandée par un serveur de l'équipe.", InterviewAt: at(-1, 15, 0)},
		{FirstName: "Mehdi", LastName: "Benali", Position: models.PositionKitchen, ContractType: models.ContractCDI,
			Notes: "Profil solide, vient d'un bistrot du quartier.", InterviewAt: at(-2, 11, 0), ReportValidatedAt: day(-1)},
		{FirstName: "Léa", LastName: "Fontaine", Position: models.PositionFloor, ContractType: models.ContractExtra,
			Notes: "Disponible pour le service de ce soir.", InterviewAt: at(-3, 16, 0), ReportValidatedAt: day(-2), TrialAt: &soon},
		{FirstName: "Antoine", LastName: "Roux", Position: models.PositionKitchen, ContractType: models.ContractCDD,
			Notes: "Remplacement d'un congé maternité.", InterviewAt: at(-3, 10, 0), ReportValidatedAt: day(-2), TrialAt: at(1, 18, 0)},
		{FirstName: "Sofia", LastName: "Laurent", Position: models.PositionFloor, ContractType: models.ContractCDI,
			Notes: "Profil hôtellerie, trilingue.", InterviewAt: at(-4, 14, 0), ReportValidatedAt: day(-3), TrialAt: at(3, 11, 0)},
		{FirstName: "Yanis", LastName: "Girard", Position: models.PositionKitchen, ContractType: models.ContractCDI,
			Notes: "Cherche un poste de chef de partie.", InterviewAt: at(-8, 10, 0), ReportValidatedAt: day(-7), TrialAt: at(-5, 18, 0),
			DebriefedAt: day(-4), Hired: true, DebriefComment: "Très bon service, l'équipe le recommande.", StartDate: day(14)},
		{FirstName: "Manon", LastName: "Chevalier", Position: models.PositionFloor, ContractType: models.ContractCDD,
			Notes: "Profil bar.", InterviewAt: at(-9, 15, 0), ReportValidatedAt: day(-8), TrialAt: at(-6, 19, 0),
			DebriefedAt: day(-5), DebriefComment: "Trop juste en salle sur un service complet."},
		{FirstName: "Julien", LastName: "Marchand", Position: models.PositionKitchen, ContractType: models.ContractExtra,
			Notes: "Ancien extra d'un autre établissement du groupe.", InterviewAt: at(-12, 10, 0), ReportValidatedAt: day(-11),
			TrialAt: at(-10, 12, 0), DebriefedAt: day(-9), Hired: true, DebriefComment: "Rapide et fiable, à garder pour les week-ends.",
			StartDate: day(-7), EndDate: day(83), WeeklyHours: &hours, ValidatedAt: day(-8),
			Payroll: &models.Payroll{Email: "julien.marchand@example.com", Phone: "06 12 34 56 78", JobTitle: "Commis de cuisine",
				BirthDate: "1998-04-12", BirthPlace: "Lyon", SocialSecurityNumber: "1 98 04 69 123 456 78",
				StreetNumber: 12, Street: "rue de la République", PostalCode: "69002", City: "Lyon"}},
	}

	// Monday of next week, in days from today (Sunday: tomorrow).
	nextMon := (8 - int(now.Weekday())) % 7
	if nextMon == 0 {
		nextMon = 7
	}
	demo = append(demo, extraCandidates(at, day, nextMon)...)
	demo = append(demo, trialCandidates(at, day, nextMon)...)

	for i := range demo {
		c := &demo[i]
		if r, ok := reports[c.FirstName]; ok {
			c.InterviewNotes = "Entretien enregistré (démo)."
			c.ReportStrengths, c.ReportConcerns, c.ReportExperience, c.ReportAvailability = r.strengths, r.concerns, r.experience, r.availability
		}
		c.CV, c.CVContentType = demoPDF, "application/pdf"
		c.CVFilename = "cv-" + strings.ToLower(c.LastName) + ".pdf"
		c.CreatedByID = hrID
		err := db.Where("first_name = ? AND last_name = ?", c.FirstName, c.LastName).FirstOrCreate(c).Error
		if err != nil {
			return err
		}
	}
	return nil
}

// genericReports are the interview reports of the bulk candidates, by position.
var genericReports = map[string]demoReport{
	models.PositionFloor:   {"Aisance relationnelle, présentation soignée, sens du service.", "Peu d'expérience sur les gros services du week-end.", "2 ans de service en salle en brasserie.", "Soirs et week-ends."},
	models.PositionKitchen: {"Rigoureux, bonne tenue de poste, respect des fiches techniques.", "Rythme des coups de feu à confirmer en conditions réelles.", "3 ans en cuisine, poste chaud et froid.", "Temps plein, horaires coupés acceptés."},
}

// extraCandidates bulk-fills the list so long lists, filters and the planning can be judged.
// Stages cycle through all eight, so every stage and contract stays represented.
func extraCandidates(at func(days, hour, min int) *time.Time, day func(days int) *time.Time, nextMon int) []models.Candidate {
	names := [][2]string{
		{"Emma", "Lambert"}, {"Louis", "Faure"}, {"Jade", "Mercier"}, {"Nathan", "Blanc"}, {"Noemie", "Barbier"}, {"Theo", "Muller"},
		{"Zoe", "Henry"}, {"Maxime", "Perrin"}, {"Lina", "Robin"}, {"Paul", "Clement"}, {"Eva", "Gauthier"}, {"Adam", "Morin"},
		{"Lucie", "Bonnet"}, {"Enzo", "Lemaire"}, {"Clara", "Dupuis"}, {"Ilyes", "Boyer"}, {"Anna", "Colin"}, {"Victor", "Masson"},
		{"Lola", "Renard"}, {"Samy", "Aubert"}, {"Margaux", "Brun"}, {"Rayan", "Meyer"}, {"Juliette", "Vidal"}, {"Gabriel", "Poulain"},
	}
	notes := []string{
		"Appel de 10 minutes, voix posée, bien renseignée sur le restaurant.",
		"Candidature spontanée, disponible rapidement.",
		"Recommandé par un membre de l'équipe.",
		"Reconversion, très motivé, première expérience en restauration.",
		"Cherche un complément de revenu en parallèle de ses études.",
		"A déjà travaillé dans le groupe, bon souvenir de l'équipe.",
	}
	contracts := []string{models.ContractCDI, models.ContractCDD, models.ContractExtra}
	positions := []string{models.PositionFloor, models.PositionKitchen}

	out := make([]models.Candidate, 0, len(names))
	for i, n := range names[:15] {
		stage := i % 8 // 0 interview to schedule ... 7 validated, same order as the Stage constants
		pos, contract := positions[i%2], contracts[i%3]
		c := models.Candidate{FirstName: n[0], LastName: n[1], Position: pos, ContractType: contract, Notes: notes[i%len(notes)]}
		if stage >= 1 {
			c.InterviewAt = at(1+i%4, 9+i%8, 0)
		}
		if stage >= 2 {
			r := genericReports[pos]
			c.InterviewAt = at(-1-i%5, 9+i%8, 0)
			c.InterviewNotes = "Entretien enregistré (démo)."
			c.ReportStrengths, c.ReportConcerns, c.ReportExperience, c.ReportAvailability = r.strengths, r.concerns, r.experience, r.availability
		}
		if stage >= 3 {
			c.ReportValidatedAt = day(-i % 4)
		}
		if stage == 4 {
			c.TrialAt = at(nextMon+1+3*(i/8), 11+i%8, 0) // Tuesday, then Friday, of next week
		}
		if stage >= 5 {
			c.TrialAt = at(-2-i%5, 12+i%6, 0)
			c.DebriefedAt = day(-1 - i%3)
			c.Hired = stage != 6
			c.DebriefComment = "Bon service, l'équipe est favorable."
			if !c.Hired {
				c.DebriefComment = "Pas assez à l'aise sur un service complet."
			}
		}
		if c.Hired {
			start := day(7 + i%10)
			c.StartDate = start
			if contract != models.ContractCDI {
				end := start.AddDate(0, 3, 0)
				c.EndDate = &end
			}
			if contract == models.ContractExtra {
				h := 10 + (i%4)*5
				c.WeeklyHours = &h
			}
		}
		if stage == 7 {
			c.ValidatedAt = day(-i % 3)
			c.Payroll = &models.Payroll{
				Email: strings.ToLower(n[0]+"."+n[1]) + "@example.com", Phone: "06 12 34 56 78", JobTitle: map[string]string{models.PositionFloor: "Serveur", models.PositionKitchen: "Commis de cuisine"}[pos],
				BirthDate: "1999-06-15", BirthPlace: "Paris", SocialSecurityNumber: "1 99 06 75 123 456 78",
				StreetNumber: 8, Street: "rue des Martyrs", PostalCode: "75009", City: "Paris",
			}
		}
		out = append(out, c)
	}
	return out
}

// trialCandidates adds next week's weekend trials: 3 on Saturday, 2 on Sunday, lunch and dinner slots.
// With the two bulk candidates (Tuesday, Friday) the week reads 0 / 1 / 0 / 0 / 1 / 3 / 2 from Monday.
func trialCandidates(at func(days, hour, min int) *time.Time, day func(days int) *time.Time, nextMon int) []models.Candidate {
	people := [][2]string{{"Basile", "Carpentier"}, {"Daphne", "Lacroix"}, {"Elias", "Bertin"}, {"Flora", "Chevallier"}, {"Gaelle", "Rey"}}
	slots := [][2]int{{12, 0}, {12, 30}, {18, 30}, {19, 0}, {19, 30}}
	contracts := []string{models.ContractCDI, models.ContractCDD, models.ContractExtra}
	positions := []string{models.PositionFloor, models.PositionKitchen}

	offsets := []int{nextMon + 5, nextMon + 5, nextMon + 5, nextMon + 6, nextMon + 6}
	out := make([]models.Candidate, 0, len(offsets))
	for i, off := range offsets {
		pos := positions[i%2]
		r := genericReports[pos]
		out = append(out, models.Candidate{
			FirstName: people[i][0], LastName: people[i][1], Position: pos, ContractType: contracts[i%3],
			Notes:           "Essai planifié (démo).",
			InterviewAt:     at(-2-i%4, 10+i%6, 0),
			InterviewNotes:  "Entretien enregistré (démo).",
			ReportStrengths: r.strengths, ReportConcerns: r.concerns, ReportExperience: r.experience, ReportAvailability: r.availability,
			ReportValidatedAt: day(-1 - i%2),
			TrialAt:           at(off, slots[i][0], slots[i][1]),
		})
	}
	return out
}

// retireDemoCandidates deletes demo candidates that earlier versions of this seed created and that
// the current one no longer has, so a database seeded before is trimmed back to the current set.
// Matched by exact first and last name, so real candidates are never touched. Harmless once done:
// shortcut: remove this function once every database has been through it.
func retireDemoCandidates(db *gorm.DB) error {
	firsts := []string{"Axel", "Brice", "Cecile", "Dylan", "Elsa", "Fanny", "Gaspard", "Hana", "Isaac", "Jeanne", "Kevin", "Laura", "Malo", "Nora"}
	lasts := []string{"Andre", "Barre", "Chauvin", "Denis", "Etienne", "Fabre", "Guillot", "Hamon", "Jacob", "Klein", "Leroy", "Maillard", "Navarro", "Olivier"}
	retired := [][2]string{
		{"Alice", "Guerin"}, {"Rose", "Nicolas"}, {"Ilyes", "Boyer"}, {"Anna", "Colin"}, {"Victor", "Masson"}, {"Lola", "Renard"},
		{"Samy", "Aubert"}, {"Margaux", "Brun"}, {"Rayan", "Meyer"}, {"Juliette", "Vidal"}, {"Gabriel", "Poulain"},
	}
	for i := 0; i < 28; i++ { // the earlier trial batch
		retired = append(retired, [2]string{firsts[i%14], lasts[(i*5+i/14)%14]})
	}
	for _, n := range retired {
		if err := db.Where("first_name = ? AND last_name = ?", n[0], n[1]).Delete(&models.Candidate{}).Error; err != nil {
			return err
		}
	}
	return nil
}
