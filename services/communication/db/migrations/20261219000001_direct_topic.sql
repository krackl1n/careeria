-- +goose Up
ALTER TABLE public.conversations ADD COLUMN direct_topic text NOT NULL DEFAULT '' CHECK(length(direct_topic)<=4096);
-- +goose Down
ALTER TABLE public.conversations DROP COLUMN direct_topic;
