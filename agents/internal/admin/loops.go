package admin

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// WorkLoop groups CRM, Dates, tasks, and jobs that came from one field moment.
type WorkLoop struct {
	ID          int64
	CompanySlug string
	ProjectID   int64
	ProjectName string
	Title       string
	Summary     string
	Status      string // open | closed
	CloseNote   string
	Source      string
	ReportID    int64
	CreatedAt   time.Time
	ClosedAt    time.Time
	Items       []WorkLoopItem
}

type WorkLoopItem struct {
	LoopID int64
	Kind   string // crm | event | task | job
	RefID  int64
	Label  string
	Href   string
	Open   bool
	Decide bool // proposed job still needs Accept
}

func (s *Store) migrateWorkLoops(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
CREATE TABLE IF NOT EXISTS work_loops (
  id BIGSERIAL PRIMARY KEY,
  company_slug TEXT NOT NULL DEFAULT 'tmp',
  project_id BIGINT NOT NULL DEFAULT 0,
  title TEXT NOT NULL DEFAULT '',
  summary TEXT NOT NULL DEFAULT '',
  status TEXT NOT NULL DEFAULT 'open',
  close_note TEXT NOT NULL DEFAULT '',
  source TEXT NOT NULL DEFAULT '',
  report_id BIGINT NOT NULL DEFAULT 0,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  closed_at TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS work_loops_open_idx ON work_loops (company_slug, status, created_at DESC);
CREATE TABLE IF NOT EXISTS work_loop_items (
  loop_id BIGINT NOT NULL REFERENCES work_loops(id) ON DELETE CASCADE,
  kind TEXT NOT NULL,
  ref_id BIGINT NOT NULL,
  PRIMARY KEY (loop_id, kind, ref_id)
);
CREATE INDEX IF NOT EXISTS work_loop_items_ref_idx ON work_loop_items (kind, ref_id);
CREATE TABLE IF NOT EXISTS close_notes (
  id BIGSERIAL PRIMARY KEY,
  kind TEXT NOT NULL,
  ref_id BIGINT NOT NULL DEFAULT 0,
  loop_id BIGINT NOT NULL DEFAULT 0,
  note TEXT NOT NULL DEFAULT '',
  actor_id BIGINT NOT NULL DEFAULT 0,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS close_notes_ref_idx ON close_notes (kind, ref_id, created_at DESC);
`)
	return err
}

func formCloseNote(r *http.Request) string {
	if r == nil {
		return ""
	}
	_ = r.ParseForm()
	n := strings.TrimSpace(r.FormValue("note"))
	if n == "" {
		n = strings.TrimSpace(r.FormValue("reason"))
	}
	return clipRunes(redactEpisodeText(n), 400)
}

func (s *Store) InsertCloseNote(ctx context.Context, kind string, refID, loopID, actorID int64, note string) error {
	note = strings.TrimSpace(note)
	if note == "" || s == nil || s.pool == nil {
		return nil
	}
	kind = strings.TrimSpace(strings.ToLower(kind))
	if kind == "" {
		return nil
	}
	_, err := s.pool.Exec(ctx, `
INSERT INTO close_notes (kind, ref_id, loop_id, note, actor_id)
VALUES ($1, $2, $3, $4, $5)
`, kind, refID, loopID, note, actorID)
	return err
}

func (s *Store) CreateWorkLoop(ctx context.Context, loop WorkLoop) (WorkLoop, error) {
	loop.Title = clipRunes(strings.TrimSpace(loop.Title), 200)
	loop.Summary = clipRunes(strings.TrimSpace(loop.Summary), 800)
	loop.CompanySlug = normalizeSlug(loop.CompanySlug)
	if !knownCompany(loop.CompanySlug) {
		loop.CompanySlug = companyTMP
	}
	if loop.Title == "" {
		loop.Title = "Field loop"
	}
	if loop.Source == "" {
		loop.Source = "report"
	}
	err := s.pool.QueryRow(ctx, `
INSERT INTO work_loops (company_slug, project_id, title, summary, source, report_id)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING id, created_at
`, loop.CompanySlug, loop.ProjectID, loop.Title, loop.Summary, loop.Source, loop.ReportID).Scan(&loop.ID, &loop.CreatedAt)
	if err != nil {
		return WorkLoop{}, err
	}
	loop.Status = "open"
	return loop, nil
}

func (s *Store) AddWorkLoopItem(ctx context.Context, loopID int64, kind string, refID int64) error {
	if loopID <= 0 || refID <= 0 {
		return nil
	}
	kind = strings.TrimSpace(strings.ToLower(kind))
	switch kind {
	case "crm", "event", "task", "job":
	default:
		return errors.New("unknown loop item kind")
	}
	_, err := s.pool.Exec(ctx, `
INSERT INTO work_loop_items (loop_id, kind, ref_id) VALUES ($1, $2, $3)
ON CONFLICT DO NOTHING
`, loopID, kind, refID)
	return err
}

func (s *Store) ListOpenWorkLoops(ctx context.Context, companySlug string, limit int) ([]WorkLoop, error) {
	companySlug = normalizeSlug(companySlug)
	if !knownCompany(companySlug) {
		companySlug = companyTMP
	}
	if limit <= 0 {
		limit = 20
	}
	rows, err := s.pool.Query(ctx, `
SELECT l.id, l.company_slug, l.project_id, COALESCE(p.name, ''), l.title, l.summary, l.status,
       COALESCE(l.close_note, ''), l.source, l.report_id, l.created_at, COALESCE(l.closed_at, to_timestamp(0))
FROM work_loops l
LEFT JOIN projects p ON p.id = l.project_id
WHERE l.company_slug = $1 AND l.status = 'open'
ORDER BY l.created_at DESC
LIMIT $2
`, companySlug, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []WorkLoop
	ids := make([]int64, 0)
	for rows.Next() {
		var l WorkLoop
		var closedAt time.Time
		if err := rows.Scan(&l.ID, &l.CompanySlug, &l.ProjectID, &l.ProjectName, &l.Title, &l.Summary, &l.Status,
			&l.CloseNote, &l.Source, &l.ReportID, &l.CreatedAt, &closedAt); err != nil {
			return nil, err
		}
		if !closedAt.IsZero() && closedAt.Unix() > 0 {
			l.ClosedAt = closedAt
		}
		out = append(out, l)
		ids = append(ids, l.ID)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	items, err := s.loopItemsFor(ctx, ids)
	if err != nil {
		return out, err
	}
	for i := range out {
		out[i].Items = items[out[i].ID]
	}
	return out, nil
}

func (s *Store) GetWorkLoop(ctx context.Context, id int64) (WorkLoop, error) {
	var l WorkLoop
	var closedAt time.Time
	err := s.pool.QueryRow(ctx, `
SELECT l.id, l.company_slug, l.project_id, COALESCE(p.name, ''), l.title, l.summary, l.status,
       COALESCE(l.close_note, ''), l.source, l.report_id, l.created_at, COALESCE(l.closed_at, to_timestamp(0))
FROM work_loops l
LEFT JOIN projects p ON p.id = l.project_id
WHERE l.id = $1
`, id).Scan(&l.ID, &l.CompanySlug, &l.ProjectID, &l.ProjectName, &l.Title, &l.Summary, &l.Status,
		&l.CloseNote, &l.Source, &l.ReportID, &l.CreatedAt, &closedAt)
	if err != nil {
		return WorkLoop{}, err
	}
	if !closedAt.IsZero() && closedAt.Unix() > 0 {
		l.ClosedAt = closedAt
	}
	items, err := s.loopItemsFor(ctx, []int64{id})
	if err != nil {
		return l, err
	}
	l.Items = items[id]
	return l, nil
}

func (s *Store) loopItemsFor(ctx context.Context, ids []int64) (map[int64][]WorkLoopItem, error) {
	out := map[int64][]WorkLoopItem{}
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := s.pool.Query(ctx, `
SELECT loop_id, kind, ref_id FROM work_loop_items
WHERE loop_id = ANY($1)
ORDER BY kind, ref_id
`, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var it WorkLoopItem
		if err := rows.Scan(&it.LoopID, &it.Kind, &it.RefID); err != nil {
			return nil, err
		}
		out[it.LoopID] = append(out[it.LoopID], it)
	}
	return out, rows.Err()
}

func (s *Store) CloseWorkLoop(ctx context.Context, id int64, note string, actorID int64) (WorkLoop, error) {
	loop, err := s.GetWorkLoop(ctx, id)
	if err != nil {
		return WorkLoop{}, err
	}
	if loop.Status == "closed" {
		return loop, nil
	}
	note = strings.TrimSpace(note)
	enriched, err := s.enrichLoopItems(ctx, loop)
	if err != nil {
		return WorkLoop{}, err
	}
	for _, it := range enriched.Items {
		switch it.Kind {
		case "crm":
			if it.Open {
				_ = s.ClearCRMDue(ctx, it.RefID, note)
			}
		case "event":
			if it.Open {
				if e, err := s.GetProjectEventByID(ctx, it.RefID); err == nil {
					_ = s.SetProjectEventStatusNote(ctx, e.ProjectID, e.ID, "delivered", note)
				}
			}
		case "task":
			if it.Open {
				_ = s.SetWorkItemStatus(ctx, it.RefID, "done")
				_ = s.InsertCloseNote(ctx, "task", it.RefID, id, actorID, note)
			}
		case "job":
			// Decide stamps stay open until Accept / Turn away.
		}
	}
	_, err = s.pool.Exec(ctx, `
UPDATE work_loops SET status = 'closed', close_note = $2, closed_at = now() WHERE id = $1
`, id, note)
	if err != nil {
		return WorkLoop{}, err
	}
	_ = s.InsertCloseNote(ctx, "loop", id, id, actorID, note)
	return s.GetWorkLoop(ctx, id)
}

func (s *Store) enrichLoopItems(ctx context.Context, loop WorkLoop) (WorkLoop, error) {
	var out []WorkLoopItem
	for _, it := range loop.Items {
		switch it.Kind {
		case "crm":
			c, err := s.GetCRMContact(ctx, it.RefID)
			if err != nil {
				continue
			}
			it.Label = pickText(c.Name, "CRM")
			it.Href = "/admin/crm/" + strconv.FormatInt(c.ID, 10)
			it.Open = c.HasDue()
		case "event":
			e, err := s.GetProjectEventByID(ctx, it.RefID)
			if err != nil {
				continue
			}
			it.Label = e.Title
			it.Href = "/admin/projects/" + strconv.FormatInt(e.ProjectID, 10) + "?tab=dates"
			it.Open = e.Planned()
			if loop.ProjectID == 0 {
				loop.ProjectID = e.ProjectID
			}
		case "task":
			w, err := s.GetWorkItem(ctx, it.RefID)
			if err != nil {
				continue
			}
			it.Label = w.Title
			it.Href = "/admin/delivery"
			it.Open = w.Open() || w.Queued()
		case "job":
			j, err := s.GetDeskJob(ctx, it.RefID)
			if err != nil {
				continue
			}
			it.Label = pickText(j.Title, j.DeskTitle())
			it.Href = deskJobHref(j)
			it.Open = j.Proposed()
			it.Decide = j.Proposed()
		}
		out = append(out, it)
	}
	loop.Items = out
	return loop, nil
}

// LoopRefIDs returns ref ids of a kind that belong to any open loop (so Today can skip duplicates).
func (s *Store) LoopRefIDs(ctx context.Context, companySlug, kind string) (map[int64]bool, error) {
	out := map[int64]bool{}
	companySlug = normalizeSlug(companySlug)
	rows, err := s.pool.Query(ctx, `
SELECT i.ref_id
FROM work_loop_items i
JOIN work_loops l ON l.id = i.loop_id
WHERE l.company_slug = $1 AND l.status = 'open' AND i.kind = $2
`, companySlug, kind)
	if err != nil {
		return out, err
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return out, err
		}
		out[id] = true
	}
	return out, rows.Err()
}
