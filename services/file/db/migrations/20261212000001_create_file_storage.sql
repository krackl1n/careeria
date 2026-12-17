-- +goose Up
CREATE TABLE public.files (
    id uuid PRIMARY KEY,
    owner_identity_id uuid NOT NULL,
    purpose text NOT NULL CHECK (purpose ~ '^[a-z][a-z0-9_]{0,127}$'),
    state text NOT NULL CHECK (state IN ('UPLOADING','CHECKING','READY','REJECTED','DELETING','DELETED')),
    declared_filename text NOT NULL CHECK (btrim(declared_filename) <> ''),
    declared_mime_type text,
    declared_size_bytes bigint CHECK (declared_size_bytes > 0),
    declared_checksum text CHECK (declared_checksum ~ '^[a-fA-F0-9]{64}$'),
    verified_mime_type text CHECK (btrim(verified_mime_type) <> ''),
    verified_size_bytes bigint CHECK (verified_size_bytes > 0),
    verified_checksum text CHECK (verified_checksum ~ '^[a-fA-F0-9]{64}$'),
    storage_object_key text NOT NULL UNIQUE CHECK (btrim(storage_object_key) <> ''),
    storage_version_id text CHECK (btrim(storage_version_id) <> ''),
    rejection_code text CHECK (rejection_code ~ '^[A-Z][A-Z0-9_]{0,63}$'),
    version bigint NOT NULL CHECK (version > 0),
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL CHECK (updated_at >= created_at),
    ready_at timestamptz CHECK (ready_at >= created_at AND ready_at <= updated_at),
    deleted_at timestamptz CHECK (deleted_at >= created_at AND deleted_at <= updated_at),
    UNIQUE (id, storage_version_id),
    CHECK (num_nonnulls(verified_mime_type, verified_size_bytes, verified_checksum) IN (0, 3)),
    CHECK (state NOT IN ('CHECKING','READY','REJECTED') OR storage_version_id IS NOT NULL),
    CHECK (state <> 'READY' OR (verified_mime_type IS NOT NULL AND storage_version_id IS NOT NULL AND ready_at IS NOT NULL)),
    CHECK (state <> 'REJECTED' OR rejection_code IS NOT NULL),
    CHECK ((state = 'DELETED') = (deleted_at IS NOT NULL))
);
CREATE INDEX files_state_updated ON public.files (state, updated_at, id);
CREATE TABLE public.file_bindings (
    id uuid PRIMARY KEY,
    file_id uuid NOT NULL REFERENCES public.files(id),
    owner_service text NOT NULL CHECK (btrim(owner_service) <> ''),
    resource_type text NOT NULL CHECK (btrim(resource_type) <> ''),
    resource_id uuid NOT NULL,
    bind_operation_id uuid NOT NULL UNIQUE,
    release_operation_id uuid UNIQUE,
    status text NOT NULL CHECK (status IN ('PENDING','ACTIVE','RELEASED')),
    version bigint NOT NULL CHECK (version > 0),
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL CHECK (updated_at >= created_at),
    released_at timestamptz CHECK (released_at >= created_at AND released_at <= updated_at),
    UNIQUE (file_id, owner_service, resource_type, resource_id),
    UNIQUE (file_id, id, owner_service),
    CHECK ((status = 'RELEASED') = (released_at IS NOT NULL)),
    CHECK ((status = 'RELEASED') = (release_operation_id IS NOT NULL))
);
CREATE INDEX file_bindings_holding ON public.file_bindings (file_id, id) WHERE status IN ('PENDING','ACTIVE');
CREATE TABLE public.upload_sessions (
    id uuid PRIMARY KEY,
    file_id uuid NOT NULL REFERENCES public.files(id),
    initial_binding_id uuid NOT NULL UNIQUE,
    caller_service text NOT NULL CHECK (btrim(caller_service) <> ''),
    begin_operation_id uuid NOT NULL,
    request_hash text NOT NULL CHECK (btrim(request_hash) <> ''),
    state text NOT NULL CHECK (state IN ('INITIALIZING','UPLOADING','COMPLETING','COMPLETED','CANCELLED','EXPIRED')),
    multipart_upload_id text CHECK (btrim(multipart_upload_id) <> ''),
    expires_at timestamptz NOT NULL CHECK (expires_at > created_at),
    last_upload_url_expires_at timestamptz CHECK (last_upload_url_expires_at > created_at AND last_upload_url_expires_at <= expires_at),
    version bigint NOT NULL CHECK (version > 0),
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL CHECK (updated_at >= created_at),
    UNIQUE (caller_service, begin_operation_id),
    FOREIGN KEY (file_id, initial_binding_id, caller_service) REFERENCES public.file_bindings(file_id, id, owner_service),
    CHECK (state NOT IN ('UPLOADING','COMPLETING','COMPLETED') OR multipart_upload_id IS NOT NULL)
);
CREATE UNIQUE INDEX upload_sessions_one_active ON public.upload_sessions (file_id) WHERE state IN ('INITIALIZING','UPLOADING','COMPLETING');
CREATE UNIQUE INDEX upload_sessions_multipart ON public.upload_sessions (file_id, multipart_upload_id) WHERE multipart_upload_id IS NOT NULL;
CREATE INDEX upload_sessions_file_horizon ON public.upload_sessions (file_id)
    INCLUDE (expires_at, last_upload_url_expires_at);
CREATE INDEX upload_sessions_expired ON public.upload_sessions (expires_at, id) WHERE state IN ('INITIALIZING','UPLOADING','COMPLETING');
CREATE INDEX upload_sessions_reconcile ON public.upload_sessions (updated_at, id) WHERE state IN ('INITIALIZING','COMPLETING');
CREATE TABLE public.file_checks (
    id uuid PRIMARY KEY,
    ordinal bigint GENERATED ALWAYS AS IDENTITY UNIQUE,
    file_id uuid NOT NULL,
    check_type text NOT NULL CHECK (check_type IN ('MIME','SIZE','CHECKSUM','ANTIVIRUS')),
    operation_id uuid NOT NULL UNIQUE,
    storage_version_id text NOT NULL,
    status text NOT NULL CHECK (status IN ('PENDING','RUNNING','PASSED','FAILED','ERROR')),
    safe_result_code text CHECK (safe_result_code ~ '^[A-Z][A-Z0-9_]{0,63}$'),
    started_at timestamptz CHECK (started_at >= created_at),
    completed_at timestamptz CHECK (completed_at >= started_at),
    created_at timestamptz NOT NULL,
    FOREIGN KEY (file_id, storage_version_id) REFERENCES public.files(id, storage_version_id),
    CHECK ((status = 'PENDING') = (started_at IS NULL)),
    CHECK ((status IN ('PENDING','RUNNING')) = (completed_at IS NULL)),
    CHECK (status NOT IN ('FAILED','ERROR') OR safe_result_code IS NOT NULL)
);
CREATE INDEX file_checks_latest ON public.file_checks (file_id, storage_version_id, check_type, ordinal DESC);
CREATE UNIQUE INDEX file_checks_one_running ON public.file_checks (file_id, storage_version_id, check_type) WHERE status IN ('PENDING','RUNNING');
CREATE TABLE public.file_cleanup_jobs (
    id uuid PRIMARY KEY,
    file_id uuid NOT NULL REFERENCES public.files(id),
    operation_id uuid NOT NULL UNIQUE,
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
CREATE UNIQUE INDEX file_cleanup_jobs_one_active ON public.file_cleanup_jobs (file_id) WHERE state IN ('PENDING','PROCESSING','RETRY');
CREATE INDEX file_cleanup_jobs_due ON public.file_cleanup_jobs (COALESCE(next_attempt_at, not_before), id) WHERE state IN ('PENDING','RETRY');
CREATE INDEX file_cleanup_jobs_expired ON public.file_cleanup_jobs (lease_until, id) WHERE state = 'PROCESSING';
-- +goose Down
DROP TABLE public.file_cleanup_jobs;
DROP TABLE public.file_checks;
DROP TABLE public.upload_sessions;
DROP TABLE public.file_bindings;
DROP TABLE public.files;
