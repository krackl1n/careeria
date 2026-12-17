-- +goose Up
CREATE TABLE public.notification_templates (
    id uuid PRIMARY KEY,
    template_key text NOT NULL UNIQUE CHECK (btrim(template_key) <> ''),
    status text NOT NULL CHECK (status IN ('ACTIVE', 'ARCHIVED')),
    version bigint NOT NULL CHECK (version > 0),
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL CHECK (updated_at >= created_at)
);
CREATE TABLE public.template_revisions (
    id uuid PRIMARY KEY,
    template_id uuid NOT NULL REFERENCES public.notification_templates(id),
    revision integer NOT NULL CHECK (revision > 0),
    channel text NOT NULL CHECK (channel IN ('IN_APP', 'EMAIL', 'PUSH', 'SMS')),
    locale text NOT NULL CHECK (btrim(locale) <> ''),
    subject_template text,
    body_template text NOT NULL CHECK (btrim(body_template) <> ''),
    status text NOT NULL CHECK (status IN ('DRAFT', 'PUBLISHED')),
    version bigint NOT NULL CHECK (version > 0),
    created_at timestamptz NOT NULL,
    UNIQUE (template_id, channel, locale, revision)
);
CREATE TABLE public.delivery_jobs (
    id uuid PRIMARY KEY,
    created_by uuid,
    recipient_id uuid NOT NULL,
    template_revision_id uuid NOT NULL REFERENCES public.template_revisions(id),
    template_payload jsonb NOT NULL,
    rendered_subject text,
    rendered_body text,
    status text NOT NULL CHECK (status IN ('PENDING','PROCESSING','RETRY','SUCCEEDED','FAILED','CANCELLED')),
    scheduled_at timestamptz NOT NULL,
    next_attempt_at timestamptz,
    attempt_count integer NOT NULL DEFAULT 0 CHECK (attempt_count >= 0),
    lease_token uuid,
    lease_until timestamptz,
    version bigint NOT NULL CHECK (version > 0),
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL CHECK (updated_at >= created_at),
    create_request_id uuid UNIQUE,
    create_request_hash text,
    UNIQUE (id, recipient_id),
    CHECK ((create_request_id IS NULL) = (create_request_hash IS NULL)),
    CHECK ((rendered_subject IS NULL) = (rendered_body IS NULL)),
    CHECK (rendered_body IS NULL OR btrim(rendered_body) <> ''),
    CHECK ((lease_token IS NULL) = (lease_until IS NULL)),
    CHECK ((status = 'PROCESSING') = (lease_token IS NOT NULL)),
    CHECK (status <> 'SUCCEEDED' OR rendered_body IS NOT NULL),
    CHECK (status <> 'RETRY' OR next_attempt_at IS NOT NULL),
    CHECK (status NOT IN ('SUCCEEDED','FAILED','CANCELLED') OR next_attempt_at IS NULL)
);
CREATE INDEX delivery_jobs_due ON public.delivery_jobs (COALESCE(next_attempt_at, scheduled_at), id)
    WHERE status IN ('PENDING', 'RETRY');
CREATE INDEX delivery_jobs_expired ON public.delivery_jobs (lease_until, id) WHERE status = 'PROCESSING';
CREATE TABLE public.delivery_attempts (
    id uuid PRIMARY KEY,
    job_id uuid NOT NULL REFERENCES public.delivery_jobs(id),
    ordinal integer NOT NULL CHECK (ordinal > 0),
    lease_token uuid NOT NULL,
    status text NOT NULL CHECK (status IN ('STARTED','SUCCEEDED','FAILED','UNKNOWN')),
    provider_message_id text,
    error_class text,
    started_at timestamptz NOT NULL,
    finished_at timestamptz,
    UNIQUE (job_id, ordinal),
    UNIQUE (job_id, lease_token),
    CHECK ((status = 'STARTED') = (finished_at IS NULL)),
    CHECK (finished_at IS NULL OR finished_at >= started_at)
);
CREATE TABLE public.in_app_notifications (
    id uuid PRIMARY KEY,
    delivery_job_id uuid NOT NULL UNIQUE,
    recipient_id uuid NOT NULL,
    title text NOT NULL,
    body text NOT NULL CHECK (btrim(body) <> ''),
    created_at timestamptz NOT NULL,
    FOREIGN KEY (delivery_job_id, recipient_id) REFERENCES public.delivery_jobs(id, recipient_id)
);
CREATE INDEX in_app_notifications_inbox ON public.in_app_notifications (recipient_id, created_at DESC, id DESC);
CREATE TABLE public.processed_events (
    consumer text NOT NULL,
    source_event_id uuid NOT NULL,
    source_hash text NOT NULL,
    outcome text NOT NULL CHECK (outcome IN ('SCHEDULED','IGNORED')),
    processed_at timestamptz NOT NULL,
    PRIMARY KEY (consumer, source_event_id)
);
CREATE TABLE public.notification_quarantine (
    consumer text NOT NULL,
    topic text NOT NULL,
    partition integer NOT NULL,
    message_offset bigint NOT NULL,
    source_hash text NOT NULL,
    error_class text NOT NULL,
    created_at timestamptz NOT NULL,
    PRIMARY KEY (consumer, topic, partition, message_offset)
);
-- +goose StatementBegin
CREATE FUNCTION public.notification_revision_immutable() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF OLD.status = 'PUBLISHED' THEN
        RAISE EXCEPTION 'published notification revision is immutable' USING ERRCODE = '23514';
    END IF;
    IF TG_OP = 'DELETE' THEN RETURN OLD; END IF;
    RETURN NEW;
END;
$$;
-- +goose StatementEnd
CREATE TRIGGER notification_revision_immutable BEFORE UPDATE OR DELETE ON public.template_revisions
    FOR EACH ROW EXECUTE FUNCTION public.notification_revision_immutable();
-- +goose StatementBegin
CREATE FUNCTION public.notification_inbox_signal() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    PERFORM pg_notify('notification_inbox', json_build_object('recipient_id', NEW.recipient_id, 'id', NEW.id)::text);
    RETURN NEW;
END;
$$;
-- +goose StatementEnd
CREATE TRIGGER notification_inbox_signal AFTER INSERT ON public.in_app_notifications
    FOR EACH ROW EXECUTE FUNCTION public.notification_inbox_signal();
INSERT INTO public.notification_templates (id, template_key, status, version, created_at, updated_at)
VALUES ('c0f6b9f1-0f38-47ee-aa39-ae64e91df001', 'system.notice', 'ACTIVE', 1, now(), now());
INSERT INTO public.template_revisions (id, template_id, revision, channel, locale, subject_template, body_template, status, version, created_at)
VALUES
    ('c0f6b9f1-0f38-47ee-aa39-ae64e91df002','c0f6b9f1-0f38-47ee-aa39-ae64e91df001',1,'IN_APP','ru','Уведомление','{{.message}}','PUBLISHED',2,now()),
    ('c0f6b9f1-0f38-47ee-aa39-ae64e91df003','c0f6b9f1-0f38-47ee-aa39-ae64e91df001',1,'IN_APP','en','Notification','{{.message}}','PUBLISHED',2,now());
-- +goose Down
DROP TABLE public.notification_quarantine;
DROP TABLE public.processed_events;
DROP TABLE public.in_app_notifications;
DROP FUNCTION public.notification_inbox_signal();
DROP TABLE public.delivery_attempts;
DROP TABLE public.delivery_jobs;
DROP TABLE public.template_revisions;
DROP FUNCTION public.notification_revision_immutable();
DROP TABLE public.notification_templates;
