package store

import (
	"database/sql"
	"strings"
	"time"
)

// Offer is one piece of proof about what a company offers, from one of its postings.
type Offer struct {
	Company  string // key: the name in lower case, letters and digits only
	Name     string
	Factor   string // visa, housing, move, pay, care, or warning / agency
	Kind     string
	Holds    bool
	Quote    string
	URL      string
	Title    string
	Location string
	Power    float64 // for pay: a year's pay in US buying power
	Seen     time.Time
}

// CompanyKey is how offers of the same company are kept together.
func CompanyKey(name string) string { k, _, _ := strings.Cut(Fingerprint(name, ""), "|"); return k }

// SaveOffers records what postings offer; a posting read again replaces what it said before.
func (d *DB) SaveOffers(offers []Offer) error {
	tx, err := d.sql.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	cleared := map[string]bool{}
	for _, o := range offers {
		if !cleared[o.URL] {
			cleared[o.URL] = true
			if _, err := tx.Exec(`DELETE FROM offers WHERE url=?`, o.URL); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(`INSERT OR REPLACE INTO offers (company, name, factor, kind, holds, quote, url, title, location, power, seen)
			VALUES (?,?,?,?,?,?,?,?,?,?,?)`, o.Company, o.Name, o.Factor, o.Kind, b2i(o.Holds), o.Quote, o.URL, o.Title, o.Location, o.Power, ts(o.Seen)); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// Offers returns everything recorded since a time, newest first.
func (d *DB) Offers(since time.Time) ([]Offer, error) {
	rows, err := d.sql.Query(`SELECT company, name, factor, kind, holds, quote, url, title, location, power, seen FROM offers WHERE seen>=? ORDER BY seen DESC, url`, ts(since))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Offer
	for rows.Next() {
		var o Offer
		var holds int
		var seen sql.NullString
		if err := rows.Scan(&o.Company, &o.Name, &o.Factor, &o.Kind, &holds, &o.Quote, &o.URL, &o.Title, &o.Location, &o.Power, &seen); err != nil {
			return nil, err
		}
		o.Holds = holds == 1
		if t := parseTS(seen); t != nil {
			o.Seen = *t
		}
		out = append(out, o)
	}
	return out, rows.Err()
}
