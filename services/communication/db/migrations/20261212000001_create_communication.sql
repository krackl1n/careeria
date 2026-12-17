-- +goose Up
CREATE TABLE public.conversations (
    id uuid PRIMARY KEY,
    create_request_id uuid NOT NULL UNIQUE,
    create_request_hash text NOT NULL CHECK (btrim(create_request_hash) <> ''),
    type text NOT NULL CHECK (type IN ('DIRECT','APPLICATION','INTERVIEW')),
    context_id uuid,
    identity_low uuid,
    identity_high uuid,
    status text NOT NULL CHECK (status IN ('ACTIVE','READ_ONLY','ARCHIVED')),
    next_sequence bigint NOT NULL CHECK (next_sequence > 0),
    version bigint NOT NULL CHECK (version > 0),
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL CHECK (updated_at >= created_at),
    CHECK (
        (type = 'DIRECT' AND context_id IS NULL AND identity_low IS NOT NULL AND identity_high IS NOT NULL AND identity_low < identity_high)
        OR (type IN ('APPLICATION','INTERVIEW') AND context_id IS NOT NULL AND identity_low IS NULL AND identity_high IS NULL)
    ),
    UNIQUE (identity_low, identity_high)
);
CREATE INDEX conversations_context ON public.conversations(type, context_id);
CREATE INDEX conversations_recent ON public.conversations(updated_at DESC, id DESC);
CREATE TABLE public.conversation_participants (
    conversation_id uuid NOT NULL REFERENCES public.conversations(id),
    identity_id uuid NOT NULL,
    role text NOT NULL CHECK (role IN ('OWNER','MEMBER')),
    status text NOT NULL CHECK (status IN ('ACTIVE','REMOVED')),
    visible_from_sequence bigint NOT NULL CHECK (visible_from_sequence > 0),
    joined_at timestamptz NOT NULL,
    removed_at timestamptz CHECK (removed_at >= joined_at),
    archived_at timestamptz CHECK (archived_at >= joined_at),
    is_muted boolean NOT NULL,
    PRIMARY KEY (conversation_id, identity_id),
    CHECK ((status = 'REMOVED') = (removed_at IS NOT NULL))
);
CREATE INDEX participants_identity ON public.conversation_participants(identity_id, conversation_id) WHERE status = 'ACTIVE';
CREATE TABLE public.message_send_operations (
    id uuid PRIMARY KEY,
    conversation_id uuid NOT NULL,
    sender_id uuid NOT NULL,
    message_id uuid NOT NULL UNIQUE,
    request_hash text NOT NULL CHECK (btrim(request_hash) <> ''),
    content text,
    reply_to_message_id uuid,
    status text NOT NULL CHECK (status IN ('PREPARING','READY','SENT','FAILED')),
    failure_code text CHECK (failure_code ~ '^[A-Z][A-Z0-9_]{0,63}$'),
    message_sequence bigint CHECK (message_sequence > 0),
    version bigint NOT NULL CHECK (version > 0),
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL CHECK (updated_at >= created_at),
    UNIQUE (id, message_id, conversation_id, sender_id),
    FOREIGN KEY (conversation_id, sender_id) REFERENCES public.conversation_participants(conversation_id, identity_id),
    CHECK ((status = 'SENT') = (message_sequence IS NOT NULL)),
    CHECK ((status = 'FAILED') = (failure_code IS NOT NULL)),
    CHECK ((status IN ('SENT','FAILED')) = (content IS NULL)),
    CHECK (reply_to_message_id IS NULL OR reply_to_message_id <> message_id)
);
CREATE INDEX send_operations_recoverable ON public.message_send_operations(updated_at, id) WHERE status IN ('PREPARING','READY','FAILED');
CREATE TABLE public.messages (
    id uuid PRIMARY KEY,
    conversation_id uuid NOT NULL,
    operation_id uuid NOT NULL UNIQUE,
    sequence bigint NOT NULL CHECK (sequence > 0),
    sender_id uuid NOT NULL,
    reply_to_message_id uuid,
    content text,
    status text NOT NULL CHECK (status IN ('SENT','EDITED','SOFT_DELETED')),
    version bigint NOT NULL CHECK (version > 0),
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL CHECK (updated_at >= created_at),
    edited_at timestamptz CHECK (edited_at >= created_at AND edited_at <= updated_at),
    deleted_at timestamptz CHECK (deleted_at >= created_at AND deleted_at <= updated_at),
    UNIQUE (conversation_id, sequence),
    UNIQUE (conversation_id, id),
    UNIQUE (conversation_id, id, sequence),
    FOREIGN KEY (conversation_id, sender_id) REFERENCES public.conversation_participants(conversation_id, identity_id),
    FOREIGN KEY (conversation_id, reply_to_message_id) REFERENCES public.messages(conversation_id, id),
    FOREIGN KEY (operation_id, id, conversation_id, sender_id) REFERENCES public.message_send_operations(id, message_id, conversation_id, sender_id),
    CHECK (reply_to_message_id IS NULL OR reply_to_message_id <> id),
    CHECK ((status = 'SOFT_DELETED') = (deleted_at IS NOT NULL)),
    CHECK ((status = 'SOFT_DELETED') = (content IS NULL)),
    CHECK (status <> 'EDITED' OR edited_at IS NOT NULL)
);
CREATE INDEX messages_replies ON public.messages(conversation_id, reply_to_message_id, sequence) WHERE reply_to_message_id IS NOT NULL;
ALTER TABLE public.message_send_operations
    ADD CONSTRAINT send_operation_reply FOREIGN KEY (conversation_id, reply_to_message_id) REFERENCES public.messages(conversation_id, id),
    ADD CONSTRAINT send_operation_result FOREIGN KEY (conversation_id, message_id, message_sequence) REFERENCES public.messages(conversation_id, id, sequence);
CREATE TABLE public.message_attachments (
    id uuid PRIMARY KEY,
    message_id uuid NOT NULL REFERENCES public.messages(id),
    file_id uuid NOT NULL,
    binding_id uuid NOT NULL UNIQUE,
    bind_operation_id uuid NOT NULL UNIQUE,
    release_operation_id uuid NOT NULL UNIQUE,
    file_name text NOT NULL CHECK (btrim(file_name) <> ''),
    size_bytes bigint NOT NULL CHECK (size_bytes > 0),
    mime_type text NOT NULL CHECK (btrim(mime_type) <> ''),
    created_at timestamptz NOT NULL,
    UNIQUE (message_id, file_id),
    CHECK (bind_operation_id <> release_operation_id)
);
CREATE TABLE public.send_operation_reservations (
    operation_id uuid NOT NULL REFERENCES public.message_send_operations(id),
    position integer NOT NULL CHECK (position >= 0),
    attachment_id uuid NOT NULL UNIQUE,
    file_id uuid NOT NULL,
    bind_operation_id uuid NOT NULL UNIQUE,
    release_operation_id uuid NOT NULL UNIQUE,
    status text NOT NULL CHECK (status IN ('PENDING','BOUND','RELEASED')),
    binding_id uuid UNIQUE,
    file_name text CHECK (btrim(file_name) <> ''),
    size_bytes bigint CHECK (size_bytes > 0),
    mime_type text CHECK (btrim(mime_type) <> ''),
    confirmed_at timestamptz,
    PRIMARY KEY (operation_id, file_id),
    UNIQUE (operation_id, position),
    CHECK (bind_operation_id <> release_operation_id),
    CHECK (
        (status = 'PENDING' AND binding_id IS NULL AND file_name IS NULL AND size_bytes IS NULL AND mime_type IS NULL AND confirmed_at IS NULL)
        OR (status IN ('BOUND','RELEASED') AND binding_id IS NOT NULL AND file_name IS NOT NULL AND size_bytes IS NOT NULL AND mime_type IS NOT NULL AND confirmed_at IS NOT NULL)
    )
);
CREATE TABLE public.conversation_read_receipts (
    conversation_id uuid NOT NULL,
    identity_id uuid NOT NULL,
    last_read_sequence bigint CHECK (last_read_sequence > 0),
    updated_at timestamptz NOT NULL,
    PRIMARY KEY (conversation_id, identity_id),
    FOREIGN KEY (conversation_id, identity_id) REFERENCES public.conversation_participants(conversation_id, identity_id),
    FOREIGN KEY (conversation_id, last_read_sequence) REFERENCES public.messages(conversation_id, sequence)
);
CREATE TABLE public.message_reactions (
    message_id uuid NOT NULL REFERENCES public.messages(id),
    identity_id uuid NOT NULL,
    emoji_code text NOT NULL CHECK (emoji_code ~ '^[A-Z][A-Z0-9_]{0,63}$'),
    created_at timestamptz NOT NULL,
    PRIMARY KEY (message_id, identity_id, emoji_code)
);
CREATE TABLE public.attachment_cleanup_jobs (
    id uuid PRIMARY KEY,
    file_id uuid NOT NULL,
    message_id uuid NOT NULL REFERENCES public.messages(id),
    binding_id uuid NOT NULL,
    bind_operation_id uuid NOT NULL UNIQUE,
    release_operation_id uuid NOT NULL UNIQUE,
    reason text NOT NULL CHECK (reason ~ '^[A-Z][A-Z0-9_]{0,63}$'),
    state text NOT NULL CHECK (state IN ('PENDING','PROCESSING','RETRY','SUCCEEDED','FAILED')),
    attempts integer NOT NULL CHECK (attempts >= 0),
    not_before timestamptz NOT NULL CHECK (not_before >= created_at),
    next_attempt_at timestamptz CHECK (next_attempt_at >= not_before),
    lease_token uuid,
    lease_until timestamptz,
    last_error_code text CHECK (last_error_code ~ '^[A-Z][A-Z0-9_]{0,63}$'),
    version bigint NOT NULL CHECK (version > 0),
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL CHECK (updated_at >= created_at),
    CHECK ((lease_token IS NULL) = (lease_until IS NULL)),
    CHECK ((state = 'PROCESSING') = (lease_token IS NOT NULL)),
    CHECK (state <> 'PROCESSING' OR (attempts > 0 AND lease_until > updated_at)),
    CHECK (state <> 'RETRY' OR next_attempt_at IS NOT NULL),
    CHECK (state NOT IN ('SUCCEEDED','FAILED') OR next_attempt_at IS NULL)
);
CREATE INDEX attachment_cleanup_due ON public.attachment_cleanup_jobs(COALESCE(next_attempt_at, not_before), id) WHERE state IN ('PENDING','RETRY');
CREATE INDEX attachment_cleanup_expired ON public.attachment_cleanup_jobs(lease_until, id) WHERE state = 'PROCESSING';
-- +goose Down
DROP TABLE public.attachment_cleanup_jobs;
DROP TABLE public.message_reactions;
DROP TABLE public.conversation_read_receipts;
DROP TABLE public.send_operation_reservations;
DROP TABLE public.message_attachments;
ALTER TABLE public.message_send_operations DROP CONSTRAINT send_operation_reply, DROP CONSTRAINT send_operation_result;
DROP TABLE public.messages;
DROP TABLE public.message_send_operations;
DROP TABLE public.conversation_participants;
DROP TABLE public.conversations;
