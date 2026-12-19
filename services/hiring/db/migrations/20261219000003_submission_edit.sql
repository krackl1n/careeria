-- +goose Up
ALTER TABLE public.applications
 ADD COLUMN vacancy_title text NOT NULL DEFAULT '',
 ADD COLUMN company_name text NOT NULL DEFAULT '',
 ADD COLUMN company_id uuid,
 ADD COLUMN submission_revision bigint NOT NULL DEFAULT 1,
 ADD COLUMN candidate_hidden boolean NOT NULL DEFAULT false;
-- +goose Down
ALTER TABLE public.applications DROP COLUMN vacancy_title, DROP COLUMN company_name,
 DROP COLUMN company_id, DROP COLUMN submission_revision, DROP COLUMN candidate_hidden;
