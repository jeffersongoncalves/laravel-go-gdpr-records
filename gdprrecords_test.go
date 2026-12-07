package gdprrecords_test

import (
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"

	"github.com/jeffersongoncalves/laravel-go-gdpr"
	"github.com/jeffersongoncalves/laravel-go-gdpr-records"
	"github.com/jeffersongoncalves/laravel-go-privacy"
)

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

func contains(t *testing.T, html string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(html, want) {
			t.Errorf("notice misses %q", want)
		}
	}
}

func TestExportsTheRecordsAndRendersTheNotice(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{
		Drivers: []db.Driver{sqlite.Driver},
		Packages: []laravel.Package{
			gdpr.New(func(cfg *privacy.Config) {
				cfg.Models = []privacy.Model{{Name: "Customer", Table: "customers", Fields: []privacy.Field{
					{Column: "email"},
					gdpr.Describe(privacy.Field{Column: "health_notes"}, gdpr.Special, "", ""),
				}}}
			}),
			gdprrecords.New(),
		},
	}, laraveltest.Env(map[string]string{
		"APP_KEY":                        "base64:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=",
		"APP_NAME":                       "Acme",
		"GDPR_CONTROLLER_ADDRESS":        "1 Main St, Dublin",
		"GDPR_REPRESENTATIVE_NAME":       "EU Rep Ltd",
		"GDPR_DPO_NAME":                  "Bia",
		"GDPR_DPO_EMAIL":                 "dpo@acme.test",
		"GDPR_SUPERVISORY_AUTHORITY":     "Data Protection Commission",
		"GDPR_SUPERVISORY_AUTHORITY_URL": "https://www.dataprotection.ie",
		"DATABASE_URL":                   "sqlite::memory:",
	}), laraveltest.RefreshDatabase)
	ctx := client.Context()
	records := gdprrecords.From(ctx)

	empty := must(records.PrivacyNotice(ctx, gdprrecords.En, ""))
	contains(t, empty, "No processing activities registered yet.")
	if strings.Contains(empty, "withdraw") {
		t.Error("no consent-based activity")
	}

	must(records.Add(ctx, gdprrecords.Activity{
		Name: "Newsletter", Purpose: "Send <news>", LegalBasis: gdpr.Consent,
		DataSubjects: []string{"Subscribers"}, Models: []string{"Customer"},
		Recipients:             []gdprrecords.Recipient{{Name: "Mailchimp", Role: "processor"}},
		InternationalTransfers: []gdprrecords.Transfer{{Country: "United States", Mechanism: "standard_clauses"}},
		Retention:              "Until you unsubscribe",
	}))

	ropa := must(records.Export(ctx))
	if ropa.Controller.Name != "Acme" || ropa.Controller.Address != "1 Main St, Dublin" ||
		ropa.Representative.Name != "EU Rep Ltd" || ropa.DPO.Email != "dpo@acme.test" {
		t.Errorf("ropa = %+v", ropa)
	}
	a := ropa.Activities[0]
	if a.LegalBasis != "consent" || a.PersonalData[1].Column != "health_notes" || a.PersonalData[1].Category != "special" {
		t.Errorf("activity = %+v", a)
	}
	client.Command("gdpr:ropa").AssertSuccessful().
		AssertOutputContains("Newsletter | consent | customers.email, customers.health_notes | Mailchimp | United States | Until you unsubscribe")
	client.Command("gdpr:ropa --json").AssertSuccessful().AssertOutputContains(`"legal_basis": "consent"`)

	contains(t, must(records.PrivacyNotice(ctx, gdprrecords.En, "/privacy/requests")),
		"Acme is the controller", "Address: 1 Main St, Dublin", "Our representative in the EU: EU Rep Ltd",
		"Send &lt;news&gt;", "Your consent (Art. 6(1)(a))", "email, health notes (special category)",
		"Mailchimp (processor)", "United States (standard contractual clauses)", "you can withdraw it at any time",
		`href="mailto:dpo@acme.test"`, `href="/privacy/requests"`,
		`<a href="https://www.dataprotection.ie">Data Protection Commission</a>.`)
	contains(t, must(records.PrivacyNotice(ctx, gdprrecords.De, "")),
		"Ihre Einwilligung (Art. 6 Abs. 1 lit. a)", "Mailchimp (Auftragsverarbeiter)")
	contains(t, must(records.PrivacyNotice(ctx, gdprrecords.Fr, "")), "Mailchimp (sous-traitant)", "l&#39;EEE")
	contains(t, must(records.PrivacyNotice(ctx, gdprrecords.Es, "")), "Mailchimp (encargado del tratamiento)")
}
