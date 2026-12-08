-- +goose Up
ALTER TABLE public.resume_cleanup_jobs ADD COLUMN version bigint NOT NULL DEFAULT 1 CHECK(version>0);
ALTER TABLE public.resume_cleanup_jobs ADD COLUMN upload_operation_id uuid;
UPDATE public.resume_cleanup_jobs j SET upload_operation_id=v.operation_id FROM public.resume_versions v WHERE v.id=j.resume_version_id;
ALTER TABLE public.resume_cleanup_jobs ALTER COLUMN upload_operation_id SET NOT NULL;
-- +goose Down
ALTER TABLE public.resume_cleanup_jobs DROP COLUMN upload_operation_id;
ALTER TABLE public.resume_cleanup_jobs DROP COLUMN version;
