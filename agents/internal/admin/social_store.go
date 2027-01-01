package admin

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// SocialPost is one organic draft or live post on the Social book.
type SocialPost struct {
	ID           int64
	ProjectID    int64
	ProjectName  string
	ProjectSlug  string
	CompanySlug  string
	Platform     string
	ContentType  string
	TargetMarket string
	Title        string
	Body         string
	ImagePrompt  string
	ImageMIME    string
	HasImage     bool
	Status       string
	PostedURL    string
	PostedAt     *time.Time
	Vote         string
	Rank         int
	FeedbackNote string
	CreatedBy    string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// SocialLesson is one sentence the next draft should remember.
type SocialLesson struct {
	ID           int64
	ProjectID    int64
	ContentType  string
	TargetMarket string
	Lesson       string
	SourcePostID int64
	CreatedAt    time.Time
}

func (s *Store) migrateSocial(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
CREATE TABLE IF NOT EXISTS social_posts (
  id BIGSERIAL PRIMARY KEY,
  project_id BIGINT REFERENCES projects(id) ON DELETE SET NULL,
  company_slug TEXT NOT NULL DEFAULT '',
  platform TEXT NOT NULL DEFAULT 'linkedin',
  content_type TEXT NOT NULL DEFAULT 'story',
  target_market TEXT NOT NULL DEFAULT '',
  title TEXT NOT NULL DEFAULT '',
  body TEXT NOT NULL DEFAULT '',
  image_prompt TEXT NOT NULL DEFAULT '',
  image_mime TEXT NOT NULL DEFAULT '',
  image_bytes BYTEA,
  status TEXT NOT NULL DEFAULT 'ready',
  posted_url TEXT NOT NULL DEFAULT '',
  posted_at TIMESTAMPTZ,
  vote TEXT NOT NULL DEFAULT '',
  rank INT NOT NULL DEFAULT 0,
  feedback_note TEXT NOT NULL DEFAULT '',
  feedback_by BIGINT,
  feedback_at TIMESTAMPTZ,
  created_by TEXT NOT NULL DEFAULT '',
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS social_posts_company_idx ON social_posts (company_slug, created_at DESC);
CREATE INDEX IF NOT EXISTS social_posts_project_idx ON social_posts (project_id, created_at DESC);
CREATE TABLE IF NOT EXISTS social_lessons (
  id BIGSERIAL PRIMARY KEY,
  project_id BIGINT REFERENCES projects(id) ON DELETE SET NULL,
  content_type TEXT NOT NULL DEFAULT '',
  target_market TEXT NOT NULL DEFAULT '',
  lesson TEXT NOT NULL,
  source_post_id BIGINT,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS social_lessons_project_idx ON social_lessons (project_id, created_at DESC);
`)
	return err
}

const socialPostSelect = `
SELECT p.id, COALESCE(p.project_id, 0), COALESCE(pr.name, ''), COALESCE(pr.slug, ''), p.company_slug,
       p.platform, p.content_type, p.target_market, p.title, p.body, p.image_prompt, p.image_mime,
       (p.image_bytes IS NOT NULL AND octet_length(p.image_bytes) > 0),
       p.status, p.posted_url, p.posted_at, p.vote, p.rank, p.feedback_note, p.created_by, p.created_at, p.updated_at
FROM social_posts p
LEFT JOIN projects pr ON pr.id = p.project_id
`

func scanSocialPost(scan func(dest ...any) error) (SocialPost, error) {
	var p SocialPost
	err := scan(&p.ID, &p.ProjectID, &p.ProjectName, &p.ProjectSlug, &p.CompanySlug,
		&p.Platform, &p.ContentType, &p.TargetMarket, &p.Title, &p.Body, &p.ImagePrompt, &p.ImageMIME,
		&p.HasImage, &p.Status, &p.PostedURL, &p.PostedAt, &p.Vote, &p.Rank, &p.FeedbackNote, &p.CreatedBy, &p.CreatedAt, &p.UpdatedAt)
	return p, err
}

func (s *Store) InsertSocialPost(ctx context.Context, p SocialPost, image []byte) (SocialPost, error) {
	if strings.TrimSpace(p.Body) == "" {
		return SocialPost{}, errors.New("post body is empty")
	}
	if p.Status == "" {
		p.Status = "ready"
	}
	var id int64
	err := s.pool.QueryRow(ctx, `
INSERT INTO social_posts (project_id, company_slug, platform, content_type, target_market, title, body, image_prompt, image_mime, image_bytes, status, created_by)
VALUES (NULLIF($1, 0), $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
RETURNING id`, p.ProjectID, p.CompanySlug, p.Platform, p.ContentType, p.TargetMarket, p.Title, p.Body, p.ImagePrompt, p.ImageMIME, image, p.Status, p.CreatedBy).Scan(&id)
	if err != nil {
		return SocialPost{}, err
	}
	return s.GetSocialPost(ctx, id)
}

func (s *Store) GetSocialPost(ctx context.Context, id int64) (SocialPost, error) {
	row := s.pool.QueryRow(ctx, socialPostSelect+` WHERE p.id = $1`, id)
	return scanSocialPost(row.Scan)
}

func (s *Store) SocialPostImage(ctx context.Context, id int64) (mime string, data []byte, err error) {
	err = s.pool.QueryRow(ctx, `SELECT image_mime, image_bytes FROM social_posts WHERE id = $1`, id).Scan(&mime, &data)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil, err
	}
	return mime, data, err
}

func (s *Store) ListSocialPosts(ctx context.Context, companySlug string, limit int) ([]SocialPost, error) {
	if limit <= 0 {
		limit = 80
	}
	q := socialPostSelect + ` WHERE ($1 = '' OR p.company_slug = $1)
ORDER BY CASE WHEN p.status = 'posted' AND p.rank = 0 THEN 0 WHEN p.status = 'ready' THEN 1 ELSE 2 END,
         p.created_at DESC
LIMIT $2`
	rows, err := s.pool.Query(ctx, q, companySlug, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []SocialPost
	for rows.Next() {
		p, err := scanSocialPost(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Store) ListSocialPostsForProject(ctx context.Context, projectID int64, limit int) ([]SocialPost, error) {
	if limit <= 0 {
		limit = 20
	}
	rows, err := s.pool.Query(ctx, socialPostSelect+` WHERE p.project_id = $1 ORDER BY p.created_at DESC LIMIT $2`, projectID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []SocialPost
	for rows.Next() {
		p, err := scanSocialPost(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Store) SetSocialRank(ctx context.Context, id, userID int64, rank int, note string) error {
	if rank < 0 || rank > 5 {
		return errors.New("rank must be 0 to 5")
	}
	_, err := s.pool.Exec(ctx, `
UPDATE social_posts SET rank = $2, feedback_note = CASE WHEN $3 <> '' THEN $3 ELSE feedback_note END,
  feedback_by = $4, feedback_at = now(), updated_at = now()
WHERE id = $1`, id, rank, strings.TrimSpace(note), userID)
	return err
}

func (s *Store) MarkSocialPosted(ctx context.Context, id int64, url string) error {
	url = strings.TrimSpace(url)
	_, err := s.pool.Exec(ctx, `
UPDATE social_posts SET status = 'posted', posted_url = $2, posted_at = COALESCE(posted_at, now()), updated_at = now()
WHERE id = $1`, id, url)
	return err
}

func (s *Store) RetireSocialPost(ctx context.Context, id int64) error {
	_, err := s.pool.Exec(ctx, `UPDATE social_posts SET status = 'retired', updated_at = now() WHERE id = $1`, id)
	return err
}

func (s *Store) InsertSocialLesson(ctx context.Context, l SocialLesson) error {
	l.Lesson = strings.TrimSpace(l.Lesson)
	if l.Lesson == "" {
		return nil
	}
	_, err := s.pool.Exec(ctx, `
INSERT INTO social_lessons (project_id, content_type, target_market, lesson, source_post_id)
VALUES (NULLIF($1, 0), $2, $3, $4, NULLIF($5, 0))`, l.ProjectID, l.ContentType, l.TargetMarket, l.Lesson, l.SourcePostID)
	return err
}

func (s *Store) ListSocialLessons(ctx context.Context, projectID int64, limit int) ([]SocialLesson, error) {
	if limit <= 0 {
		limit = 12
	}
	rows, err := s.pool.Query(ctx, `
SELECT id, COALESCE(project_id, 0), content_type, target_market, lesson, COALESCE(source_post_id, 0), created_at
FROM social_lessons
WHERE ($1 = 0 OR project_id = $1 OR project_id IS NULL)
ORDER BY created_at DESC
LIMIT $2`, projectID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []SocialLesson
	for rows.Next() {
		var l SocialLesson
		if err := rows.Scan(&l.ID, &l.ProjectID, &l.ContentType, &l.TargetMarket, &l.Lesson, &l.SourcePostID, &l.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

func (p SocialPost) StatusStamp() string {
	switch p.Status {
	case "posted":
		return "ok"
	case "retired":
		return "dark"
	default:
		return "brass"
	}
}

func (p SocialPost) NeedsFeedback() bool {
	return p.Status == "posted" && p.Rank == 0
}

func (p SocialPost) PlatformLabel() string {
	switch p.Platform {
	case "x":
		return "X"
	case "facebook":
		return "Facebook"
	case "instagram":
		return "Instagram"
	default:
		return "LinkedIn"
	}
}
