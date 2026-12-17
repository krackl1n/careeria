-- +goose Up
CREATE TABLE public.conversation_creation_requests (
    request_id uuid PRIMARY KEY,
    conversation_id uuid NOT NULL REFERENCES public.conversations(id),
    request_hash text NOT NULL CHECK (btrim(request_hash) <> ''),
    created_at timestamptz NOT NULL
);
INSERT INTO public.conversation_creation_requests (request_id, conversation_id, request_hash, created_at)
SELECT create_request_id, id, create_request_hash, created_at FROM public.conversations;
CREATE INDEX conversation_requests_resource ON public.conversation_creation_requests(conversation_id);
-- +goose Down
DROP TABLE public.conversation_creation_requests;
