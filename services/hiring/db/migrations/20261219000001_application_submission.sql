-- +goose Up
ALTER TABLE public.applications
 ADD COLUMN resume_id uuid,
 ADD COLUMN resume_version_id uuid,
 ADD COLUMN resume_title text NOT NULL DEFAULT '',
 ADD COLUMN cover_letter text NOT NULL DEFAULT '' CHECK (char_length(cover_letter) <= 4000),
 ADD CONSTRAINT application_resume_pair CHECK ((resume_id IS NULL) = (resume_version_id IS NULL));

-- +goose Down
ALTER TABLE public.applications
 DROP COLUMN resume_id, DROP COLUMN resume_version_id, DROP COLUMN resume_title, DROP COLUMN cover_letter;
