package admin

import (
	"context"
	"net/http"
	"strings"
)

const (
	companyTMP       = "tmp"
	companyIGetBelle = "igetbelle"
	companyCookie    = "desk_company"
)

// Company is one CAC office on this desk (TheMobileProf or IGetBelle Technologies).
// Ventures (bets or a graduated startup) hang under a company; Books and letterhead stay company-scoped.
type Company struct {
	Slug      string
	Name      string
	ShortName string
	LegalName string
}

func defaultCompanies() []Company {
	return []Company{
		{
			Slug:      companyTMP,
			Name:      "TheMobileProf",
			ShortName: "TMP",
			LegalName: "TheMobileProf Technologies",
		},
		{
			Slug:      companyIGetBelle,
			Name:      "IGetBelle",
			ShortName: "IGetBelle",
			LegalName: "IGetBelle Technologies",
		},
	}
}

func knownCompany(slug string) bool {
	slug = normalizeSlug(slug)
	for _, c := range defaultCompanies() {
		if c.Slug == slug {
			return true
		}
	}
	return false
}

func companyBySlug(slug string) Company {
	slug = normalizeSlug(slug)
	for _, c := range defaultCompanies() {
		if c.Slug == slug {
			return c
		}
	}
	return defaultCompanies()[0]
}

func defaultCompanyForProject(slug string) string {
	switch normalizeSlug(slug) {
	case "momlaunchpad", "igetbelle":
		return companyIGetBelle
	default:
		return companyTMP
	}
}

func (s *Store) migrateCompanies(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
CREATE TABLE IF NOT EXISTS companies (
  slug TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  short_name TEXT NOT NULL DEFAULT '',
  legal_name TEXT NOT NULL DEFAULT '',
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
ALTER TABLE projects ADD COLUMN IF NOT EXISTS company_slug TEXT NOT NULL DEFAULT 'tmp';
CREATE INDEX IF NOT EXISTS projects_company_idx ON projects (company_slug);
`)
	if err != nil {
		return err
	}
	for _, c := range defaultCompanies() {
		if _, err := s.pool.Exec(ctx, `
INSERT INTO companies (slug, name, short_name, legal_name)
VALUES ($1, $2, $3, $4)
ON CONFLICT (slug) DO UPDATE SET
  name = EXCLUDED.name,
  short_name = EXCLUDED.short_name,
  legal_name = EXCLUDED.legal_name
`, c.Slug, c.Name, c.ShortName, c.LegalName); err != nil {
			return err
		}
	}
	_, err = s.pool.Exec(ctx, `
UPDATE projects SET company_slug = $1
WHERE slug IN ('momlaunchpad', 'igetbelle')
`, companyIGetBelle)
	return err
}

func (s *Store) ListCompanies(ctx context.Context) ([]Company, error) {
	rows, err := s.pool.Query(ctx, `
SELECT slug, name, COALESCE(short_name, ''), COALESCE(legal_name, '')
FROM companies ORDER BY CASE slug WHEN 'tmp' THEN 0 WHEN 'igetbelle' THEN 1 ELSE 2 END, name
`)
	if err != nil {
		return defaultCompanies(), nil
	}
	defer rows.Close()
	var out []Company
	for rows.Next() {
		var c Company
		if err := rows.Scan(&c.Slug, &c.Name, &c.ShortName, &c.LegalName); err != nil {
			return defaultCompanies(), nil
		}
		out = append(out, c)
	}
	if len(out) == 0 {
		return defaultCompanies(), nil
	}
	return out, rows.Err()
}

func readCompanySlug(r *http.Request) string {
	if r == nil {
		return companyTMP
	}
	if q := normalizeSlug(r.URL.Query().Get("company")); knownCompany(q) {
		return q
	}
	if c, err := r.Cookie(companyCookie); err == nil {
		if slug := normalizeSlug(c.Value); knownCompany(slug) {
			return slug
		}
	}
	return companyTMP
}

func (s *Server) setCompanyCookie(w http.ResponseWriter, slug string) {
	slug = normalizeSlug(slug)
	if !knownCompany(slug) {
		slug = companyTMP
	}
	http.SetCookie(w, &http.Cookie{
		Name:     companyCookie,
		Value:    slug,
		Path:     "/admin",
		MaxAge:   86400 * 400,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   s != nil && s.cookieSecure,
	})
}

func (s *Server) companySwitchPOST(w http.ResponseWriter, r *http.Request) {
	u := s.requireAdmin(w, r)
	if u == nil {
		return
	}
	if !canOffice(u) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	slug := normalizeSlug(r.FormValue("company"))
	if !knownCompany(slug) {
		slug = companyTMP
	}
	s.setCompanyCookie(w, slug)
	next := strings.TrimSpace(r.FormValue("next"))
	if next == "" || !strings.HasPrefix(next, "/admin") {
		next = "/admin/"
	}
	http.Redirect(w, r, next, http.StatusSeeOther)
}
