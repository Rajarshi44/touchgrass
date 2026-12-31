package store

import "time"

// Draft is one version of a document written for a job. Every version is kept: a rewrite
// adds one and never replaces the last.
type Draft struct {
	ID       int64     `json:"id"`
	At       time.Time `json:"at"`
	How      string    `json:"how"` // what made it: "Written by AI", "Changed: shorter", "Edited by you"
	Markdown string    `json:"markdown,omitempty"`
}

// AddDraft keeps a version, unless it is the same text as the newest one.
func (d *DB) AddDraft(jobID, kind, how, markdown string, at time.Time) error {
	var last string
	d.sql.QueryRow(`SELECT markdown FROM drafts WHERE job_id=? AND kind=? ORDER BY id DESC LIMIT 1`, jobID, kind).Scan(&last)
	if last == markdown {
		return nil
	}
	_, err := d.sql.Exec(`INSERT INTO drafts (job_id, kind, at, how, markdown) VALUES (?,?,?,?,?)`, jobID, kind, ts(at), how, markdown)
	return err
}

// Drafts lists the versions of a document, newest first.
func (d *DB) Drafts(jobID, kind string) ([]Draft, error) {
	rows, err := d.sql.Query(`SELECT id, at, how, markdown FROM drafts WHERE job_id=? AND kind=? ORDER BY id DESC`, jobID, kind)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Draft
	for rows.Next() {
		var x Draft
		var at string
		if err := rows.Scan(&x.ID, &at, &x.How, &x.Markdown); err != nil {
			return nil, err
		}
		x.At, _ = time.Parse(time.RFC3339, at)
		out = append(out, x)
	}
	return out, rows.Err()
}
