package gdprrecords

import (
	"context"
	"fmt"
	"html"
	"slices"
	"strings"
)

// Locale is the language of the privacy notice.
type Locale string

const (
	En Locale = "en"
	De Locale = "de"
	Es Locale = "es"
	Fr Locale = "fr"
)

type texts struct {
	title, updatedAt, controller, controllerText, address, contact, representative, dpo, processing,
	purpose, legalBasis, data, dataSubjects, recipients, transfers, retention, none, rights,
	rightsIntro, withdraw, rightsRequest, rightsContact, complaint string
	rightsList []string
	// labels are the legal bases, categories, recipient roles and transfer mechanisms.
	labels map[string]string
}

var en = texts{
	title:          "Privacy notice",
	updatedAt:      "Last updated on :date.",
	controller:     "Who is responsible for your data",
	controllerText: ":name is the controller of the personal data described in this notice.",
	address:        "Address",
	contact:        "Contact",
	representative: "Our representative in the EU",
	dpo:            "Data protection officer",
	processing:     "How we process your data",
	purpose:        "Purpose",
	legalBasis:     "Lawful basis",
	data:           "Data",
	dataSubjects:   "Whose data",
	recipients:     "Shared with",
	transfers:      "Transfers outside the EEA",
	retention:      "How long we keep it",
	none:           "No processing activities registered yet.",
	rights:         "Your rights",
	rightsIntro:    "Under the GDPR you have the right to:",
	rightsList: []string{
		"Access your personal data (Art. 15)",
		"Have inaccurate data rectified (Art. 16)",
		"Have your data erased (Art. 17)",
		"Restrict the processing (Art. 18)",
		"Receive your data in a portable format (Art. 20)",
		"Object to the processing, including for direct marketing (Art. 21)",
		"Not be subject to a decision based solely on automated processing (Art. 22)",
	},
	withdraw:      "Where we rely on your consent, you can withdraw it at any time. This does not affect processing carried out before you withdrew it.",
	rightsRequest: "Make a request",
	rightsContact: "To exercise your rights, contact us or our data protection officer.",
	complaint:     "You also have the right to lodge a complaint with a supervisory authority",
	labels: map[string]string{
		"special":                 "special category",
		"criminal":                "criminal records",
		"consent":                 "Your consent (Art. 6(1)(a))",
		"contract":                "Performance of a contract with you (Art. 6(1)(b))",
		"legal_obligation":        "Compliance with a legal obligation (Art. 6(1)(c))",
		"vital_interests":         "Protection of vital interests (Art. 6(1)(d))",
		"public_task":             "A task in the public interest (Art. 6(1)(e))",
		"legitimate_interests":    "Our legitimate interests (Art. 6(1)(f))",
		"processor":               "processor",
		"controller":              "controller",
		"public_authority":        "public authority",
		"adequacy":                "adequacy decision",
		"standard_clauses":        "standard contractual clauses",
		"binding_corporate_rules": "binding corporate rules",
		"codes_certification":     "approved code of conduct or certification",
		"derogation":              "derogation for a specific situation (Art. 49)",
	},
}

var de = texts{
	title:          "Datenschutzerklärung",
	updatedAt:      "Zuletzt aktualisiert am :date.",
	controller:     "Wer für Ihre Daten verantwortlich ist",
	controllerText: ":name ist Verantwortlicher für die in dieser Erklärung beschriebenen personenbezogenen Daten.",
	address:        "Anschrift",
	contact:        "Kontakt",
	representative: "Unser Vertreter in der EU",
	dpo:            "Datenschutzbeauftragter",
	processing:     "Wie wir Ihre Daten verarbeiten",
	purpose:        "Zweck",
	legalBasis:     "Rechtsgrundlage",
	data:           "Daten",
	dataSubjects:   "Betroffene Personen",
	recipients:     "Empfänger",
	transfers:      "Übermittlungen außerhalb des EWR",
	retention:      "Speicherdauer",
	none:           "Noch keine Verarbeitungstätigkeiten erfasst.",
	rights:         "Ihre Rechte",
	rightsIntro:    "Nach der DSGVO haben Sie das Recht auf:",
	rightsList: []string{
		"Auskunft über Ihre personenbezogenen Daten (Art. 15)",
		"Berichtigung unrichtiger Daten (Art. 16)",
		"Löschung Ihrer Daten (Art. 17)",
		"Einschränkung der Verarbeitung (Art. 18)",
		"Datenübertragbarkeit (Art. 20)",
		"Widerspruch gegen die Verarbeitung, auch gegen Direktwerbung (Art. 21)",
		"Keiner ausschließlich automatisierten Entscheidung unterworfen zu werden (Art. 22)",
	},
	withdraw:      "Soweit wir uns auf Ihre Einwilligung stützen, können Sie diese jederzeit widerrufen. Die Rechtmäßigkeit der bis zum Widerruf erfolgten Verarbeitung bleibt davon unberührt.",
	rightsRequest: "Antrag stellen",
	rightsContact: "Um Ihre Rechte auszuüben, wenden Sie sich an uns oder an unseren Datenschutzbeauftragten.",
	complaint:     "Sie haben außerdem das Recht, sich bei einer Aufsichtsbehörde zu beschweren",
	labels: map[string]string{
		"special":                 "besondere Kategorie",
		"criminal":                "strafrechtliche Daten",
		"consent":                 "Ihre Einwilligung (Art. 6 Abs. 1 lit. a)",
		"contract":                "Erfüllung eines Vertrags mit Ihnen (Art. 6 Abs. 1 lit. b)",
		"legal_obligation":        "Erfüllung einer rechtlichen Verpflichtung (Art. 6 Abs. 1 lit. c)",
		"vital_interests":         "Schutz lebenswichtiger Interessen (Art. 6 Abs. 1 lit. d)",
		"public_task":             "Aufgabe im öffentlichen Interesse (Art. 6 Abs. 1 lit. e)",
		"legitimate_interests":    "Unsere berechtigten Interessen (Art. 6 Abs. 1 lit. f)",
		"processor":               "Auftragsverarbeiter",
		"controller":              "Verantwortlicher",
		"public_authority":        "Behörde",
		"adequacy":                "Angemessenheitsbeschluss",
		"standard_clauses":        "Standardvertragsklauseln",
		"binding_corporate_rules": "verbindliche interne Datenschutzvorschriften",
		"codes_certification":     "genehmigte Verhaltensregeln oder Zertifizierung",
		"derogation":              "Ausnahme für bestimmte Fälle (Art. 49)",
	},
}

var es = texts{
	title:          "Política de privacidad",
	updatedAt:      "Última actualización: :date.",
	controller:     "Quién es responsable de sus datos",
	controllerText: ":name es el responsable del tratamiento de los datos personales descritos en esta política.",
	address:        "Dirección",
	contact:        "Contacto",
	representative: "Nuestro representante en la UE",
	dpo:            "Delegado de protección de datos",
	processing:     "Cómo tratamos sus datos",
	purpose:        "Finalidad",
	legalBasis:     "Base jurídica",
	data:           "Datos",
	dataSubjects:   "Interesados",
	recipients:     "Destinatarios",
	transfers:      "Transferencias fuera del EEE",
	retention:      "Plazo de conservación",
	none:           "Aún no hay actividades de tratamiento registradas.",
	rights:         "Sus derechos",
	rightsIntro:    "El RGPD le reconoce el derecho a:",
	rightsList: []string{
		"Acceder a sus datos personales (art. 15)",
		"Rectificar los datos inexactos (art. 16)",
		"Suprimir sus datos (art. 17)",
		"Limitar el tratamiento (art. 18)",
		"La portabilidad de sus datos (art. 20)",
		"Oponerse al tratamiento, también a la mercadotecnia directa (art. 21)",
		"No ser objeto de decisiones basadas únicamente en el tratamiento automatizado (art. 22)",
	},
	withdraw:      "Cuando nos basamos en su consentimiento, puede retirarlo en cualquier momento, sin que ello afecte a la licitud del tratamiento anterior.",
	rightsRequest: "Presentar una solicitud",
	rightsContact: "Para ejercer sus derechos, contáctenos o contacte a nuestro delegado de protección de datos.",
	complaint:     "También tiene derecho a presentar una reclamación ante una autoridad de control",
	labels: map[string]string{
		"special":                 "categoría especial",
		"criminal":                "datos penales",
		"consent":                 "Su consentimiento (art. 6(1)(a))",
		"contract":                "La ejecución de un contrato con usted (art. 6(1)(b))",
		"legal_obligation":        "El cumplimiento de una obligación legal (art. 6(1)(c))",
		"vital_interests":         "La protección de intereses vitales (art. 6(1)(d))",
		"public_task":             "Una misión de interés público (art. 6(1)(e))",
		"legitimate_interests":    "Nuestros intereses legítimos (art. 6(1)(f))",
		"processor":               "encargado del tratamiento",
		"controller":              "responsable del tratamiento",
		"public_authority":        "autoridad pública",
		"adequacy":                "decisión de adecuación",
		"standard_clauses":        "cláusulas contractuales tipo",
		"binding_corporate_rules": "normas corporativas vinculantes",
		"codes_certification":     "código de conducta o certificación aprobados",
		"derogation":              "excepción para situaciones específicas (art. 49)",
	},
}

var fr = texts{
	title:          "Politique de confidentialité",
	updatedAt:      "Dernière mise à jour le :date.",
	controller:     "Qui est responsable de vos données",
	controllerText: ":name est responsable du traitement des données personnelles décrites dans cette politique.",
	address:        "Adresse",
	contact:        "Contact",
	representative: "Notre représentant dans l'UE",
	dpo:            "Délégué à la protection des données",
	processing:     "Comment nous traitons vos données",
	purpose:        "Finalité",
	legalBasis:     "Base juridique",
	data:           "Données",
	dataSubjects:   "Personnes concernées",
	recipients:     "Destinataires",
	transfers:      "Transferts hors de l'EEE",
	retention:      "Durée de conservation",
	none:           "Aucune activité de traitement enregistrée pour le moment.",
	rights:         "Vos droits",
	rightsIntro:    "Le RGPD vous donne le droit :",
	rightsList: []string{
		"d'accéder à vos données personnelles (art. 15)",
		"de faire rectifier des données inexactes (art. 16)",
		"de faire effacer vos données (art. 17)",
		"de limiter le traitement (art. 18)",
		"à la portabilité de vos données (art. 20)",
		"de vous opposer au traitement, y compris à la prospection (art. 21)",
		"de ne pas faire l'objet d'une décision fondée exclusivement sur un traitement automatisé (art. 22)",
	},
	withdraw:      "Lorsque nous nous fondons sur votre consentement, vous pouvez le retirer à tout moment, sans remettre en cause le traitement effectué avant ce retrait.",
	rightsRequest: "Faire une demande",
	rightsContact: "Pour exercer vos droits, contactez-nous ou contactez notre délégué à la protection des données.",
	complaint:     "Vous avez également le droit d'introduire une réclamation auprès d'une autorité de contrôle",
	labels: map[string]string{
		"special":                 "catégorie particulière",
		"criminal":                "données pénales",
		"consent":                 "Votre consentement (art. 6(1)(a))",
		"contract":                "L'exécution d'un contrat avec vous (art. 6(1)(b))",
		"legal_obligation":        "Le respect d'une obligation légale (art. 6(1)(c))",
		"vital_interests":         "La sauvegarde des intérêts vitaux (art. 6(1)(d))",
		"public_task":             "Une mission d'intérêt public (art. 6(1)(e))",
		"legitimate_interests":    "Nos intérêts légitimes (art. 6(1)(f))",
		"processor":               "sous-traitant",
		"controller":              "responsable du traitement",
		"public_authority":        "autorité publique",
		"adequacy":                "décision d'adéquation",
		"standard_clauses":        "clauses contractuelles types",
		"binding_corporate_rules": "règles d'entreprise contraignantes",
		"codes_certification":     "code de conduite ou certification approuvés",
		"derogation":              "dérogation pour une situation particulière (art. 49)",
	},
}

var locales = map[Locale]*texts{En: &en, De: &de, Es: &es, Fr: &fr}

func (t *texts) label(key string) string {
	if label, ok := t.labels[key]; ok {
		return label
	}
	return key
}

func (t *texts) named(name, key string) string {
	if key == "" {
		return name
	}
	return name + " (" + t.label(key) + ")"
}

var e = html.EscapeString

// PrivacyNotice renders the privacy notice (Arts. 13 and 14) as an HTML
// <article class="gdpr-privacy-policy">, built from the records: controller, representative and
// DPO, each activity, the data subject rights (Arts. 15 to 22), consent withdrawal when an
// activity relies on consent, and the supervisory authority. rightsURL links to where requests
// are made; empty, the DPO is the contact. An unknown locale renders English.
func (p *Package) PrivacyNotice(ctx context.Context, locale Locale, rightsURL string) (string, error) {
	t, ok := locales[locale]
	if !ok {
		t = &en
	}
	ropa, err := p.Export(ctx)
	if err != nil {
		return "", err
	}
	var out strings.Builder
	w := func(format string, args ...any) { fmt.Fprintf(&out, format, args...) }

	w(`<article class="gdpr-privacy-policy"><h2>%s</h2>`, e(t.title))
	if !ropa.UpdatedAt.IsZero() {
		w("<p>%s</p>", e(strings.ReplaceAll(t.updatedAt, ":date", ropa.UpdatedAt.Format("02/01/2006"))))
	}

	w("<section><h3>%s</h3>", e(t.controller))
	if name := ropa.Controller.Name; name != "" {
		w("<p>%s</p>", e(strings.ReplaceAll(t.controllerText, ":name", name)))
	}
	out.WriteString("<ul>")
	for _, item := range [][2]string{{t.address, ropa.Controller.Address}, {t.contact, ropa.Controller.Contact}} {
		if item[1] != "" {
			w("<li>%s: %s</li>", e(item[0]), e(item[1]))
		}
	}
	if rep := ropa.Representative; rep.Name != "" {
		w("<li>%s: %s", e(t.representative), e(rep.Name))
		if rep.Contact != "" {
			w(" &middot; %s", e(rep.Contact))
		}
		out.WriteString("</li>")
	}
	out.WriteString("</ul>")
	if dpo := ropa.DPO; dpo.Name != "" || dpo.Email != "" {
		w(`<address class="gdpr-dpo">%s:`, e(t.dpo))
		if dpo.Name != "" {
			w(" <span>%s</span>", e(dpo.Name))
		}
		if dpo.Email != "" {
			w(` &middot; <a href="mailto:%[1]s">%[1]s</a>`, e(dpo.Email))
		}
		if dpo.Phone != "" {
			digits := strings.Map(func(r rune) rune {
				if r == '+' || (r >= '0' && r <= '9') {
					return r
				}
				return -1
			}, dpo.Phone)
			w(` &middot; <a href="tel:%s">%s</a>`, digits, e(dpo.Phone))
		}
		out.WriteString("</address>")
	}
	out.WriteString("</section>")

	w("<section><h3>%s</h3>", e(t.processing))
	if len(ropa.Activities) == 0 {
		w("<p>%s</p>", e(t.none))
	}
	entry := func(term, value string) { w("<dt>%s</dt><dd>%s</dd>", e(term), e(value)) }
	consent := false
	for _, a := range ropa.Activities {
		consent = consent || a.LegalBasis == "consent"
		w("<section><h4>%s</h4><dl>", e(a.Name))
		entry(t.purpose, a.Purpose)
		if a.LegalBasis != "" {
			entry(t.legalBasis, t.label(a.LegalBasis))
		}
		data := slices.Clone(a.DataCategories)
		for _, d := range a.PersonalData {
			column := strings.ReplaceAll(d.Column, "_", " ")
			if d.Category == "special" || d.Category == "criminal" {
				column += " (" + t.label(d.Category) + ")"
			}
			if !slices.Contains(data, column) {
				data = append(data, column)
			}
		}
		if len(data) > 0 {
			entry(t.data, strings.Join(data, ", "))
		}
		if len(a.DataSubjects) > 0 {
			entry(t.dataSubjects, strings.Join(a.DataSubjects, ", "))
		}
		if len(a.Recipients) > 0 {
			var names []string
			for _, r := range a.Recipients {
				names = append(names, t.named(r.Name, r.Role))
			}
			entry(t.recipients, strings.Join(names, ", "))
		}
		if len(a.InternationalTransfers) > 0 {
			var names []string
			for _, tr := range a.InternationalTransfers {
				names = append(names, t.named(tr.Country, tr.Mechanism))
			}
			entry(t.transfers, strings.Join(names, ", "))
		}
		if a.Retention != "" {
			entry(t.retention, a.Retention)
		}
		out.WriteString("</dl></section>")
	}
	out.WriteString("</section>")

	w("<section><h3>%s</h3><p>%s</p><ul>", e(t.rights), e(t.rightsIntro))
	for _, right := range t.rightsList {
		w("<li>%s</li>", e(right))
	}
	out.WriteString("</ul>")
	if consent {
		w("<p>%s</p>", e(t.withdraw))
	}
	if rightsURL != "" {
		w(`<p><a href="%s">%s</a></p>`, e(rightsURL), e(t.rightsRequest))
	} else {
		w("<p>%s</p>", e(t.rightsContact))
	}
	w("<p>%s", e(t.complaint))
	switch authority := p.config.SupervisoryAuthority; {
	case authority.Name != "" && authority.URL != "":
		w(`: <a href="%s">%s</a>.`, e(authority.URL), e(authority.Name))
	case authority.Name != "":
		w(": %s.", e(authority.Name))
	default:
		out.WriteString(".")
	}
	out.WriteString("</p></section></article>")
	return out.String(), nil
}
