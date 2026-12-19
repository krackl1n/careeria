-- +goose Up
ALTER TABLE public.applications
 ADD COLUMN review_company_id uuid,
 ADD COLUMN review_status text NOT NULL DEFAULT '' CHECK (review_status IN ('','REQUESTED','APPROVED','DECLINED')),
 ADD COLUMN review_vacancy_title text NOT NULL DEFAULT '',
 ADD COLUMN review_requested_by uuid,
 ADD COLUMN review_requested_at timestamptz,
 ADD COLUMN reviewed_by uuid,
 ADD COLUMN reviewed_at timestamptz,
 ADD CONSTRAINT distinct_reviewers CHECK (reviewed_by <> review_requested_by);
CREATE INDEX application_reviews ON public.applications(review_company_id,id) WHERE review_company_id IS NOT NULL;

-- +goose Down
ALTER TABLE public.applications DROP COLUMN review_company_id, DROP COLUMN review_status,
 DROP COLUMN review_vacancy_title, DROP COLUMN review_requested_by, DROP COLUMN review_requested_at,
 DROP COLUMN reviewed_by, DROP COLUMN reviewed_at;
