-- +goose Up
ALTER TABLE public.vacancies ADD COLUMN seniority text NOT NULL DEFAULT '', ADD COLUMN specialization text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE public.vacancies DROP COLUMN seniority, DROP COLUMN specialization;
