package admin

import (
	"context"
	"errors"
	"strings"
	"time"
)

// FeatureIntent is a named ask for a developer: name + description on a company or venture.
// It does not turn a feature on; it records what to build next.
type FeatureIntent struct {
	ID          int64
	CompanySlug string
	ProjectID   int64
	ProjectName string
	Name        string
	Description string
	Status      string // wanted | building | done
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (f FeatureIntent) StatusLabel() string {
	switch f.Status {
	case "building":
		return "Building"
	case "done":
		return "Done"
	default:
		return "Wanted"
	}
}

func (f FeatureIntent) StatusStamp() string {
	switch f.Status {
	case "building":
		return "brass"
	case "done":
		return "ok"
	default:
		return "dark"
	}
}

func (s *Store) migrateFeatureIntents(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
CREATE TABLE IF NOT EXISTS feature_intents (
  id BIGSERIAL PRIMARY KEY,
  company_slug TEXT NOT NULL DEFAULT 'tmp',
  project_id BIGINT NOT NULL DEFAULT 0,
  name TEXT NOT NULL,
  description TEXT NOT NULL DEFAULT '',
  status TEXT NOT NULL DEFAULT 'wanted',
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS feature_intents_company_idx ON feature_intents (company_slug, status, updated_at DESC);
`)
	return err
}

func cleanFeatureIntent(name, description, status string) (FeatureIntent, error) {
	name = strings.TrimSpace(name)
	description = strings.TrimSpace(description)
	status = strings.TrimSpace(strings.ToLower(status))
	if name == "" {
		return FeatureIntent{}, errors.New("name the feature")
	}
	if description == "" {
		return FeatureIntent{}, errors.New("describe what to build")
	}
	switch status {
	case "", "wanted":
		status = "wanted"
	case "building", "done":
	default:
		return FeatureIntent{}, errors.New("status must be wanted, building, or done")
	}
	if len(name) > 120 {
		name = name[:120]
	}
	if len(description) > 2000 {
		description = description[:2000]
	}
	return FeatureIntent{Name: name, Description: description, Status: status}, nil
}

func (s *Store) ListFeatureIntents(ctx context.Context, companySlug string, limit int) ([]FeatureIntent, error) {
	companySlug = normalizeSlug(companySlug)
	if companySlug == "" {
		companySlug = companyTMP
	}
	if limit <= 0 {
		limit = 40
	}
	rows, err := s.pool.Query(ctx, `
SELECT f.id, f.company_slug, f.project_id, COALESCE(p.name, ''), f.name, f.description, f.status, f.created_at, f.updated_at
FROM feature_intents f
LEFT JOIN projects p ON p.id = f.project_id
WHERE f.company_slug = $1
ORDER BY
  CASE f.status WHEN 'wanted' THEN 0 WHEN 'building' THEN 1 ELSE 2 END,
  f.updated_at DESC
LIMIT $2
`, companySlug, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []FeatureIntent
	for rows.Next() {
		var f FeatureIntent
		if err := rows.Scan(&f.ID, &f.CompanySlug, &f.ProjectID, &f.ProjectName, &f.Name, &f.Description, &f.Status, &f.CreatedAt, &f.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

func (s *Store) CreateFeatureIntent(ctx context.Context, companySlug string, projectID int64, name, description string) (FeatureIntent, error) {
	clean, err := cleanFeatureIntent(name, description, "wanted")
	if err != nil {
		return FeatureIntent{}, err
	}
	companySlug = normalizeSlug(companySlug)
	if !knownCompany(companySlug) {
		companySlug = companyTMP
	}
	if projectID < 0 {
		projectID = 0
	}
	var id int64
	err = s.pool.QueryRow(ctx, `
INSERT INTO feature_intents (company_slug, project_id, name, description, status)
VALUES ($1, $2, $3, $4, 'wanted')
RETURNING id
`, companySlug, projectID, clean.Name, clean.Description).Scan(&id)
	if err != nil {
		return FeatureIntent{}, err
	}
	return s.GetFeatureIntent(ctx, id)
}

func (s *Store) GetFeatureIntent(ctx context.Context, id int64) (FeatureIntent, error) {
	row := s.pool.QueryRow(ctx, `
SELECT f.id, f.company_slug, f.project_id, COALESCE(p.name, ''), f.name, f.description, f.status, f.created_at, f.updated_at
FROM feature_intents f
LEFT JOIN projects p ON p.id = f.project_id
WHERE f.id = $1
`, id)
	var f FeatureIntent
	err := row.Scan(&f.ID, &f.CompanySlug, &f.ProjectID, &f.ProjectName, &f.Name, &f.Description, &f.Status, &f.CreatedAt, &f.UpdatedAt)
	return f, err
}

func (s *Store) SetFeatureIntentStatus(ctx context.Context, id int64, status string) error {
	status = strings.TrimSpace(strings.ToLower(status))
	switch status {
	case "wanted", "building", "done":
	default:
		return errors.New("status must be wanted, building, or done")
	}
	tag, err := s.pool.Exec(ctx, `
UPDATE feature_intents SET status = $2, updated_at = now() WHERE id = $1
`, id, status)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return errors.New("feature not found")
	}
	return nil
}
