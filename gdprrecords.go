// Package gdprrecords is the GDPR records of processing activities (Art. 30) for Laravel for Go:
// the controller, its EU representative (Art. 27), the DPO (Art. 37(7)) and each processing
// activity, joined with the personal data declared on the laravel-go-gdpr models it processes.
// gdpr:ropa prints or exports them, and PrivacyNotice renders a privacy notice (Arts. 13 and 14)
// from them in English, German, Spanish or French.
package gdprrecords

import (
	"context"
	"encoding/json"
	"flag"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/schema"

	"github.com/jeffersongoncalves/laravel-go-gdpr"
	"github.com/jeffersongoncalves/laravel-go-privacy"
)

// Recipient is who the data is shared with. Role: processor, controller or public_authority.
type Recipient struct {
	Name string `json:"name"`
	Role string `json:"role,omitempty"`
}

// Transfer is a transfer outside the EEA (Chapter V). Mechanism: adequacy, standard_clauses,
// binding_corporate_rules, codes_certification or derogation (Art. 49).
type Transfer struct {
	Country   string `json:"country"`
	Mechanism string `json:"mechanism,omitempty"`
}

// ProcessingActivity is a stored processing activity.
type ProcessingActivity struct {
	ID                     int64
	Name                   string
	Purpose                string
	LegalBasis             *string
	DataSubjects           *db.JSON[[]string]
	DataCategories         *db.JSON[[]string]
	Models                 *db.JSON[[]string]
	Recipients             *db.JSON[[]Recipient]
	InternationalTransfers *db.JSON[[]Transfer]
	Retention              *string
	SecurityMeasures       *string
	CreatedAt              time.Time
	UpdatedAt              time.Time
}

func (ProcessingActivity) TableName() string { return "gdpr_processing_activities" }

// Activity is a processing activity to register.
type Activity struct {
	Name, Purpose  string
	LegalBasis     gdpr.LegalBasis
	DataSubjects   []string
	DataCategories []string
	// Models are privacy model names: their declared columns join the record.
	Models                 []string
	Recipients             []Recipient
	InternationalTransfers []Transfer
	Retention              string
	SecurityMeasures       string
}

// Controller is GDPR_CONTROLLER_NAME (default APP_NAME), GDPR_CONTROLLER_ADDRESS and
// GDPR_CONTROLLER_CONTACT.
type Controller struct {
	Name    string `json:"name,omitempty"`
	Address string `json:"address,omitempty"`
	Contact string `json:"contact,omitempty"`
}

// Representative is GDPR_REPRESENTATIVE_NAME and GDPR_REPRESENTATIVE_CONTACT: for controllers
// outside the EU (Art. 27).
type Representative struct {
	Name    string `json:"name,omitempty"`
	Contact string `json:"contact,omitempty"`
}

// DPO is GDPR_DPO_NAME, GDPR_DPO_EMAIL and GDPR_DPO_PHONE (Art. 37(7)).
type DPO struct {
	Name  string `json:"name,omitempty"`
	Email string `json:"email,omitempty"`
	Phone string `json:"phone,omitempty"`
}

// SupervisoryAuthority is GDPR_SUPERVISORY_AUTHORITY and GDPR_SUPERVISORY_AUTHORITY_URL: where to
// complain (Art. 13(2)(d)).
type SupervisoryAuthority struct {
	Name string `json:"name,omitempty"`
	URL  string `json:"url,omitempty"`
}

// Config is the controller, representative, DPO and supervisory authority.
type Config struct {
	Controller           Controller
	Representative       Representative
	DPO                  DPO
	SupervisoryAuthority SupervisoryAuthority
}

// Package registers the gdpr_processing_activities migration and gdpr:ropa.
type Package struct {
	configure []func(cfg *Config)
	config    Config
}

// New returns the package. configure runs after the env vars.
func New(configure ...func(cfg *Config)) *Package { return &Package{configure: configure} }

// Register reads GDPR_CONTROLLER_*, GDPR_REPRESENTATIVE_*, GDPR_DPO_* and
// GDPR_SUPERVISORY_AUTHORITY*, adds the migration, the command and the service.
func (p *Package) Register(app *laravel.Registrar) error {
	env := app.Env()
	s := func(name string) string { return env.String(name, "") }
	cfg := Config{
		Controller: Controller{Name: env.String("GDPR_CONTROLLER_NAME", app.Config().App.Name),
			Address: s("GDPR_CONTROLLER_ADDRESS"), Contact: s("GDPR_CONTROLLER_CONTACT")},
		Representative:       Representative{Name: s("GDPR_REPRESENTATIVE_NAME"), Contact: s("GDPR_REPRESENTATIVE_CONTACT")},
		DPO:                  DPO{Name: s("GDPR_DPO_NAME"), Email: s("GDPR_DPO_EMAIL"), Phone: s("GDPR_DPO_PHONE")},
		SupervisoryAuthority: SupervisoryAuthority{Name: s("GDPR_SUPERVISORY_AUTHORITY"), URL: s("GDPR_SUPERVISORY_AUTHORITY_URL")},
	}
	for _, c := range p.configure {
		c(&cfg)
	}
	p.config = cfg
	app.Services(p)
	app.Migrations(Migrations...)
	app.Commands(&RopaCommand{})
	return nil
}

// From resolves the registered service.
func From(ctx context.Context) *Package { return laravel.ServicesOf[*Package](ctx) }

// DPO is the data protection officer (Art. 37(7)).
func (p *Package) DPO() DPO { return p.config.DPO }

func jsonOf[T any](v T) *db.JSON[T] {
	j := db.NewJSON(v)
	return &j
}

func opt(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// Add stores a processing activity.
func (p *Package) Add(ctx context.Context, a Activity) (ProcessingActivity, error) {
	activity := ProcessingActivity{Name: a.Name, Purpose: a.Purpose, LegalBasis: opt(string(a.LegalBasis)),
		DataSubjects: jsonOf(a.DataSubjects), DataCategories: jsonOf(a.DataCategories), Models: jsonOf(a.Models),
		Recipients: jsonOf(a.Recipients), InternationalTransfers: jsonOf(a.InternationalTransfers),
		Retention: opt(a.Retention), SecurityMeasures: opt(a.SecurityMeasures)}
	err := model.Create(ctx, &activity)
	return activity, err
}

// PersonalData is one declared column an activity processes.
type PersonalData struct {
	Table     string `json:"table"`
	Column    string `json:"column"`
	Category  string `json:"category,omitempty"`
	Retention string `json:"retention,omitempty"`
}

// Record is an activity of the records.
type Record struct {
	Name                   string         `json:"name"`
	Purpose                string         `json:"purpose"`
	LegalBasis             string         `json:"legal_basis,omitempty"`
	DataSubjects           []string       `json:"data_subjects"`
	DataCategories         []string       `json:"data_categories"`
	PersonalData           []PersonalData `json:"personal_data"`
	Recipients             []Recipient    `json:"recipients"`
	InternationalTransfers []Transfer     `json:"international_transfers"`
	Retention              string         `json:"retention,omitempty"`
	SecurityMeasures       string         `json:"security_measures,omitempty"`
}

// Ropa is the records of processing activities (Art. 30(1)).
type Ropa struct {
	Controller     Controller     `json:"controller"`
	Representative Representative `json:"representative"`
	DPO            DPO            `json:"dpo"`
	Activities     []Record       `json:"activities"`
	// UpdatedAt is the latest change of an activity (zero without activities).
	UpdatedAt time.Time `json:"-"`
}

func list[T any](j *db.JSON[[]T]) []T {
	if j == nil || j.V == nil {
		return []T{}
	}
	return j.V
}

func text(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// Export returns the records: controller, representative, DPO, and each activity (by name) with
// the declared personal data of the models it processes.
func (p *Package) Export(ctx context.Context) (Ropa, error) {
	activities, err := model.Query[ProcessingActivity]().OrderBy("name").Get(ctx)
	if err != nil {
		return Ropa{}, err
	}
	inventory := privacy.From(ctx).Inventory()
	ropa := Ropa{Controller: p.config.Controller, Representative: p.config.Representative, DPO: p.config.DPO, Activities: []Record{}}
	for _, a := range activities {
		if a.UpdatedAt.After(ropa.UpdatedAt) {
			ropa.UpdatedAt = a.UpdatedAt
		}
		personal := []PersonalData{}
		for _, m := range list(a.Models) {
			for _, row := range inventory {
				if row["model"] == m {
					personal = append(personal, PersonalData{row["table"], row["column"], row["category"], row["retention"]})
				}
			}
		}
		ropa.Activities = append(ropa.Activities, Record{Name: a.Name, Purpose: a.Purpose, LegalBasis: text(a.LegalBasis),
			DataSubjects: list(a.DataSubjects), DataCategories: list(a.DataCategories), PersonalData: personal,
			Recipients: list(a.Recipients), InternationalTransfers: list(a.InternationalTransfers),
			Retention: text(a.Retention), SecurityMeasures: text(a.SecurityMeasures)})
	}
	return ropa, nil
}

func joined(values []string) string {
	if len(values) == 0 {
		return "-"
	}
	return strings.Join(values, ", ")
}

func dash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

// RopaCommand is gdpr:ropa [--json].
type RopaCommand struct{ json bool }

func (*RopaCommand) Name() string { return "gdpr:ropa" }
func (*RopaCommand) Description() string {
	return "Print the GDPR records of processing activities (Art. 30)"
}
func (c *RopaCommand) Flags(flags *flag.FlagSet) {
	flags.BoolVar(&c.json, "json", false, "Print the full record as JSON")
}
func (c *RopaCommand) Run(ctx context.Context, out *console.Console) error {
	ropa, err := From(ctx).Export(ctx)
	if err != nil {
		return err
	}
	if c.json {
		b, err := json.MarshalIndent(ropa, "", "  ")
		if err != nil {
			return err
		}
		out.Line(string(b))
		return nil
	}
	out.Line("Activity | Legal basis | Personal data | Recipients | International | Retention")
	for _, a := range ropa.Activities {
		var columns, recipients, countries []string
		for _, d := range a.PersonalData {
			columns = append(columns, d.Table+"."+d.Column)
		}
		for _, r := range a.Recipients {
			recipients = append(recipients, r.Name)
		}
		for _, t := range a.InternationalTransfers {
			countries = append(countries, t.Country)
		}
		out.Linef("%s | %s | %s | %s | %s | %s", a.Name, dash(a.LegalBasis), joined(columns), joined(recipients),
			joined(countries), dash(a.Retention))
	}
	if ropa.DPO.Email == "" {
		out.Line("No data protection officer contact: set GDPR_DPO_EMAIL (Art. 37(7)).")
	}
	return nil
}

// Migrations creates gdpr_processing_activities; Register adds it.
var Migrations = []db.Migration{{Name: "2026_12_07_200000_create_gdpr_processing_activities_table", Run: func(ctx context.Context) error {
	return schema.Create(ctx, "gdpr_processing_activities", func(t *schema.Blueprint) {
		t.ID()
		t.String("name")
		t.Text("purpose")
		t.String("legal_basis").Length(30).Nullable()
		t.JSON("data_subjects").Nullable()
		t.JSON("data_categories").Nullable()
		// Privacy models processed by this activity: their declared columns join the record.
		t.JSON("models").Nullable()
		t.JSON("recipients").Nullable()
		t.JSON("international_transfers").Nullable()
		t.String("retention").Nullable()
		t.Text("security_measures").Nullable()
		t.Timestamps()
	})
}}}
