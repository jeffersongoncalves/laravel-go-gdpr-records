![Laravel Go GDPR Records](banners/laravel-go-gdpr-records.png)

# Laravel Go GDPR Records

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-gdpr-records?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-gdpr-records/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-gdpr-records/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-gdpr-records/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-gdpr-records?style=flat-square)](LICENSE.md)

GDPR records of processing activities (Art. 30) for [Laravel for Go](https://go.laravel.com): the controller, its EU representative (Art. 27), the DPO (Art. 37(7)) and each processing activity, joined with the personal data declared on the [laravel-go-gdpr](https://github.com/jeffersongoncalves/laravel-go-gdpr) models it processes. `gdpr:ropa` prints or exports them, and `PrivacyNotice` renders a privacy notice (Arts. 13 and 14) from them in English, German, Spanish or French.

Go port of [jeffersongoncalves/laravel-gdpr-records](https://github.com/jeffersongoncalves/laravel-gdpr-records).

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-gdpr-records
```

```go
laravel.Options{
	Packages: []laravel.Package{
		gdpr.New(func(cfg *privacy.Config) { cfg.Models = ... }),
		gdprrecords.New(), // gdpr_processing_activities migration + gdpr:ropa
	},
}
```

| Env | Default |
|---|---|
| `GDPR_CONTROLLER_NAME` | `APP_NAME` |
| `GDPR_CONTROLLER_ADDRESS`, `GDPR_CONTROLLER_CONTACT` | |
| `GDPR_REPRESENTATIVE_NAME`, `GDPR_REPRESENTATIVE_CONTACT` | Controllers outside the EU (Art. 27) |
| `GDPR_DPO_NAME`, `GDPR_DPO_EMAIL`, `GDPR_DPO_PHONE` | |
| `GDPR_SUPERVISORY_AUTHORITY`, `GDPR_SUPERVISORY_AUTHORITY_URL` | Where to complain (Art. 13(2)(d)) |

## Usage

```go
records := gdprrecords.From(r)

records.Add(r, gdprrecords.Activity{
	Name: "Newsletter", Purpose: "Send news", LegalBasis: gdpr.Consent,
	DataSubjects: []string{"Subscribers"},
	Models:       []string{"Customer"}, // its declared columns join the record
	Recipients:   []gdprrecords.Recipient{{Name: "Mailchimp", Role: "processor"}},
	InternationalTransfers: []gdprrecords.Transfer{{Country: "United States", Mechanism: "standard_clauses"}},
	Retention:    "Until you unsubscribe",
})

ropa, err := records.Export(r)                                        // controller, representative, DPO, activities
html, err := records.PrivacyNotice(r, gdprrecords.De, "/privacy/requests") // <article class="gdpr-privacy-policy">
```

Serve the notice from a route (`web.HTML(html)` or inside your layout). It lists the data subject rights (Arts. 15 to 22), adds the consent withdrawal paragraph when an activity relies on consent, and names the supervisory authority. Without a rights URL, the notice points to you and the DPO. Locales: `En`, `De`, `Es`, `Fr`.

```bash
your-app gdpr:ropa          # one line per activity
your-app gdpr:ropa --json
```

Errors come back as `error` (query errors). Differences from the PHP package: no Blade view (the notice is built HTML, escaped), and activities are stored with `Add` (no admin screen).

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
