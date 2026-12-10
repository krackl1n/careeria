-- +goose Up

CREATE TABLE public.companies (
    id uuid PRIMARY KEY,
    create_request_id uuid UNIQUE,
    create_request_hash text,
    name text NOT NULL CHECK (length(btrim(name)) > 0),
    legal_name text,
    registration_country text CHECK (registration_country ~ '^[A-Z]{2}$'),
    registration_number text,
    description text,
    website_url text,
    lifecycle text NOT NULL CHECK (lifecycle IN ('ACTIVE', 'BLOCKED')),
    blocked_at timestamptz,
    blocked_by uuid,
    block_reason text,
    version bigint NOT NULL CHECK (version > 0),
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL CHECK (updated_at >= created_at),
    CONSTRAINT ck_company_request_pair CHECK ((create_request_id IS NULL) = (create_request_hash IS NULL)),
    CONSTRAINT ck_company_request_hash CHECK (create_request_hash IS NULL OR length(btrim(create_request_hash)) > 0),
    CONSTRAINT ck_company_block CHECK (
        lifecycle <> 'BLOCKED' OR (
            blocked_at IS NOT NULL AND blocked_by IS NOT NULL
            AND block_reason IS NOT NULL AND length(btrim(block_reason)) > 0
        )
    )
);

CREATE TABLE public.company_members (
    id uuid PRIMARY KEY,
    company_id uuid NOT NULL REFERENCES public.companies(id),
    identity_id uuid NOT NULL,
    role text NOT NULL CHECK (role IN ('OWNER', 'ADMIN', 'RECRUITER', 'HIRING_MANAGER')),
    status text NOT NULL CHECK (status IN ('ACTIVE', 'SUSPENDED', 'REMOVED')),
    version bigint NOT NULL CHECK (version > 0),
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL CHECK (updated_at >= created_at),
    CONSTRAINT ux_member_identity UNIQUE (company_id, identity_id)
);
CREATE INDEX ix_members_status_role ON public.company_members (company_id, status, role);
CREATE INDEX ix_members_page ON public.company_members (company_id, created_at DESC, id DESC);

CREATE TABLE public.company_invitations (
    id uuid PRIMARY KEY,
    create_request_id uuid UNIQUE,
    create_request_hash text,
    company_id uuid NOT NULL REFERENCES public.companies(id),
    invitee_identity_id uuid NOT NULL,
    proposed_role text NOT NULL CHECK (proposed_role IN ('ADMIN', 'RECRUITER', 'HIRING_MANAGER')),
    status text NOT NULL CHECK (status IN ('PENDING', 'ACCEPTED', 'REVOKED', 'EXPIRED')),
    invited_by uuid NOT NULL,
    expires_at timestamptz NOT NULL CHECK (expires_at > created_at),
    accepted_at timestamptz,
    version bigint NOT NULL CHECK (version > 0),
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL CHECK (updated_at >= created_at),
    CONSTRAINT ck_invitation_request_pair CHECK ((create_request_id IS NULL) = (create_request_hash IS NULL)),
    CONSTRAINT ck_invitation_request_hash CHECK (create_request_hash IS NULL OR length(btrim(create_request_hash)) > 0),
    CONSTRAINT ck_invitation_accepted CHECK (status <> 'ACCEPTED' OR accepted_at IS NOT NULL)
);
CREATE UNIQUE INDEX ux_invitation_pending ON public.company_invitations (company_id, invitee_identity_id) WHERE status = 'PENDING';
CREATE INDEX ix_invitations_page ON public.company_invitations (company_id, created_at DESC, id DESC);
CREATE INDEX ix_invitations_expiry ON public.company_invitations (expires_at, id) WHERE status = 'PENDING';

CREATE TABLE public.verification_requests (
    id uuid PRIMARY KEY,
    create_request_id uuid UNIQUE,
    create_request_hash text,
    company_id uuid NOT NULL REFERENCES public.companies(id),
    submitted_by uuid NOT NULL,
    ordinal bigint NOT NULL CHECK (ordinal > 0),
    status text NOT NULL CHECK (status IN ('PENDING', 'APPROVED', 'REJECTED', 'CANCELLED', 'SUPERSEDED')),
    submitted_legal_name text NOT NULL CHECK (length(btrim(submitted_legal_name)) > 0),
    submitted_registration_country text NOT NULL CHECK (submitted_registration_country ~ '^[A-Z]{2}$'),
    submitted_registration_number text NOT NULL CHECK (length(btrim(submitted_registration_number)) > 0),
    submitted_at timestamptz NOT NULL,
    decided_by uuid,
    decided_at timestamptz CHECK (decided_at >= submitted_at),
    decision_reason text,
    version bigint NOT NULL CHECK (version > 0),
    CONSTRAINT ux_verification_ordinal UNIQUE (company_id, ordinal),
    CONSTRAINT ck_verification_request_pair CHECK ((create_request_id IS NULL) = (create_request_hash IS NULL)),
    CONSTRAINT ck_verification_request_hash CHECK (create_request_hash IS NULL OR length(btrim(create_request_hash)) > 0),
    CONSTRAINT ck_verification_decision CHECK (
        status NOT IN ('APPROVED', 'REJECTED', 'SUPERSEDED') OR (decided_by IS NOT NULL AND decided_at IS NOT NULL)
    )
);
CREATE UNIQUE INDEX ux_verification_pending ON public.verification_requests (company_id) WHERE status = 'PENDING';

CREATE TABLE public.company_audit_events (
    id uuid PRIMARY KEY,
    company_id uuid NOT NULL REFERENCES public.companies(id),
    actor_id uuid NOT NULL,
    action text NOT NULL CHECK (length(btrim(action)) > 0),
    subject_id uuid,
    reason text,
    occurred_at timestamptz NOT NULL
);
CREATE INDEX ix_company_audit_time ON public.company_audit_events (company_id, occurred_at, id);

-- +goose Down

DROP TABLE public.company_audit_events;
DROP TABLE public.verification_requests;
DROP TABLE public.company_invitations;
DROP TABLE public.company_members;
DROP TABLE public.companies;
