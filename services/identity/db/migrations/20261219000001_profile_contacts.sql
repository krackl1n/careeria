-- +goose Up
ALTER TABLE public.identity_profiles
    ADD COLUMN city varchar(120),
    ADD COLUMN contact_phone varchar(16);

-- +goose Down
ALTER TABLE public.identity_profiles DROP COLUMN city, DROP COLUMN contact_phone;
