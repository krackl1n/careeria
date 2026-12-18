-- +goose Up
ALTER TABLE public.vacancies ADD COLUMN company_name text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE public.vacancies DROP COLUMN company_name;
