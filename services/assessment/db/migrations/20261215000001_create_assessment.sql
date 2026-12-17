-- +goose Up

CREATE TABLE public.assessment_templates (
    id uuid PRIMARY KEY,
    company_id uuid NOT NULL,
    title text NOT NULL CHECK (btrim(title) <> ''),
    last_revision_ordinal bigint NOT NULL CHECK (last_revision_ordinal BETWEEN 1 AND 4294967295),
    version bigint NOT NULL CHECK (version > 0),
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL CHECK (updated_at >= created_at),
    create_request_id uuid NOT NULL UNIQUE,
    create_request_hash text NOT NULL CHECK (btrim(create_request_hash) <> '')
);
CREATE INDEX assessment_templates_company_page ON public.assessment_templates(company_id,created_at DESC,id DESC);

CREATE TABLE public.template_revisions (
    id uuid PRIMARY KEY,
    template_id uuid NOT NULL REFERENCES public.assessment_templates(id),
    ordinal bigint NOT NULL CHECK (ordinal BETWEEN 1 AND 4294967295),
    assessment_type text CHECK (assessment_type IN ('PRACTICAL_CODE','LIVE_CODING')),
    scoring_kind text CHECK (scoring_kind IN ('STRICT_AUTO','WEIGHTED','LIVE_CODING_RUBRIC')),
    algorithm_version text CHECK (algorithm_version ~ '^[A-Za-z0-9][A-Za-z0-9_.-]*$'),
    automatic_weight integer CHECK (automatic_weight BETWEEN 0 AND 10000),
    manual_weight integer CHECK (manual_weight BETWEEN 0 AND 10000),
    time_limit_minutes integer CHECK (time_limit_minutes BETWEEN 10 AND 4320),
    passing_threshold integer CHECK (passing_threshold BETWEEN 0 AND 10000),
    status text NOT NULL CHECK (status IN ('DRAFT','PUBLISHED')),
    version bigint NOT NULL CHECK (version > 0),
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL CHECK (updated_at >= created_at),
    published_at timestamptz,
    create_request_id uuid NOT NULL UNIQUE,
    create_request_hash text NOT NULL CHECK (btrim(create_request_hash) <> ''),
    UNIQUE(template_id,ordinal),
    CHECK (num_nonnulls(scoring_kind,algorithm_version,automatic_weight,manual_weight) IN (0,4)),
    CHECK (automatic_weight + manual_weight = 10000),
    CHECK (scoring_kind <> 'STRICT_AUTO' OR (automatic_weight=10000 AND manual_weight=0)),
    CHECK (scoring_kind <> 'LIVE_CODING_RUBRIC' OR (automatic_weight=0 AND manual_weight=10000)),
    CHECK ((status='PUBLISHED') = (published_at IS NOT NULL)),
    CHECK (published_at IS NULL OR (published_at >= created_at AND published_at <= updated_at)),
    CHECK (status <> 'PUBLISHED' OR num_nonnulls(assessment_type,scoring_kind,time_limit_minutes,passing_threshold)=4)
);

CREATE TABLE public.revision_criteria (
    revision_id uuid NOT NULL REFERENCES public.template_revisions(id),
    key text NOT NULL CHECK (key ~ '^[a-z][a-z0-9_]*$'),
    title text NOT NULL CHECK (btrim(title) <> ''),
    weight integer NOT NULL CHECK (weight BETWEEN 1 AND 10000),
    position integer NOT NULL CHECK (position >= 0),
    PRIMARY KEY(revision_id,key),
    UNIQUE(revision_id,position)
);
CREATE TABLE public.assessment_tasks (
    id uuid PRIMARY KEY,
    revision_id uuid NOT NULL REFERENCES public.template_revisions(id),
    title text NOT NULL CHECK (btrim(title) <> ''),
    instructions text NOT NULL,
    test_suite_file_id uuid,
    maximum_score bigint NOT NULL CHECK (maximum_score > 0),
    position bigint NOT NULL CHECK (position BETWEEN 0 AND 4294967295),
    allowed_languages text[] NOT NULL DEFAULT '{}',
    UNIQUE(revision_id,id),
    UNIQUE(revision_id,position)
);

CREATE TABLE public.assessment_sessions (
    id uuid PRIMARY KEY,
    revision_id uuid NOT NULL REFERENCES public.template_revisions(id),
    candidate_id uuid NOT NULL,
    application_id uuid NOT NULL,
    status text NOT NULL CHECK (status IN ('SCHEDULED','IN_PROGRESS','SUBMITTED','EVALUATED','EXPIRED')),
    valid_until timestamptz NOT NULL,
    started_at timestamptz,
    expires_at timestamptz,
    submitted_at timestamptz,
    final_score integer CHECK (final_score BETWEEN 0 AND 10000),
    is_passed boolean,
    algorithm_version text,
    evaluation_session_version bigint CHECK (evaluation_session_version > 0),
    evaluated_at timestamptz,
    version bigint NOT NULL CHECK (version > 0),
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL CHECK (updated_at >= created_at),
    create_request_id uuid NOT NULL UNIQUE,
    create_request_hash text NOT NULL CHECK (btrim(create_request_hash) <> ''),
    UNIQUE(revision_id,id),
    CHECK (valid_until > created_at),
    CHECK ((started_at IS NULL) = (expires_at IS NULL)),
    CHECK (started_at IS NULL OR (started_at >= created_at AND started_at < valid_until AND expires_at > started_at)),
    CHECK (submitted_at IS NULL OR (started_at IS NOT NULL AND submitted_at >= started_at AND submitted_at < expires_at)),
    CHECK (status <> 'SCHEDULED' OR started_at IS NULL),
    CHECK (status NOT IN ('IN_PROGRESS','SUBMITTED','EVALUATED') OR started_at IS NOT NULL),
    CHECK ((status IN ('SUBMITTED','EVALUATED')) = (submitted_at IS NOT NULL)),
    CHECK (num_nonnulls(final_score,is_passed,algorithm_version,evaluation_session_version,evaluated_at) IN (0,5)),
    CHECK ((status='EVALUATED') = (evaluated_at IS NOT NULL)),
    CHECK (evaluated_at IS NULL OR (evaluated_at >= submitted_at AND evaluated_at <= updated_at AND evaluation_session_version < version))
);
CREATE INDEX assessment_sessions_candidate_page ON public.assessment_sessions(candidate_id,created_at DESC,id DESC);
CREATE INDEX assessment_sessions_application ON public.assessment_sessions(application_id);
CREATE INDEX assessment_sessions_start_expiry ON public.assessment_sessions(valid_until,id) WHERE status='SCHEDULED';
CREATE INDEX assessment_sessions_run_expiry ON public.assessment_sessions(expires_at,id) WHERE status='IN_PROGRESS';

CREATE TABLE public.session_reviewers (
    session_id uuid NOT NULL REFERENCES public.assessment_sessions(id),
    reviewer_identity_id uuid NOT NULL,
    position integer NOT NULL CHECK (position >= 0),
    PRIMARY KEY(session_id,reviewer_identity_id),
    UNIQUE(session_id,position)
);
CREATE TABLE public.task_submissions (
    id uuid PRIMARY KEY,
    revision_id uuid NOT NULL,
    session_id uuid NOT NULL,
    task_id uuid NOT NULL,
    language text NOT NULL CHECK (language ~ '^[a-z][a-z0-9_+.-]*$'),
    source_code text NOT NULL CHECK (octet_length(source_code) BETWEEN 1 AND 262144),
    status text NOT NULL CHECK (status IN ('PENDING','RUNNING','PASSED','FAILED','COMPILATION_ERROR','TIMEOUT')),
    runner_operation_id uuid NOT NULL UNIQUE,
    execution_time_ms bigint CHECK (execution_time_ms >= 0),
    peak_memory_bytes bigint CHECK (peak_memory_bytes >= 0),
    version bigint NOT NULL CHECK (version > 0),
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL CHECK (updated_at >= created_at),
    create_request_id uuid NOT NULL UNIQUE,
    create_request_hash text NOT NULL CHECK (btrim(create_request_hash) <> ''),
    UNIQUE(session_id,id),
    UNIQUE(id,runner_operation_id),
    FOREIGN KEY(revision_id,session_id) REFERENCES public.assessment_sessions(revision_id,id),
    FOREIGN KEY(revision_id,task_id) REFERENCES public.assessment_tasks(revision_id,id)
);
CREATE INDEX task_submissions_latest ON public.task_submissions(session_id,task_id,created_at DESC,id DESC);
CREATE INDEX task_submissions_page ON public.task_submissions(session_id,created_at DESC,id DESC);

CREATE TABLE public.runner_jobs (
    submission_id uuid PRIMARY KEY,
    runner_operation_id uuid NOT NULL UNIQUE,
    status text NOT NULL CHECK (status IN ('PENDING','DISPATCHING','DISPATCHED','RETRY','FAILED')),
    attempts integer NOT NULL CHECK (attempts >= 0),
    next_attempt_at timestamptz,
    lease_token uuid,
    lease_until timestamptz,
    last_error_code text NOT NULL DEFAULT '' CHECK (last_error_code='' OR last_error_code ~ '^[A-Z][A-Z0-9_]*$'),
    version bigint NOT NULL CHECK (version > 0),
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL CHECK (updated_at >= created_at),
    FOREIGN KEY(submission_id,runner_operation_id) REFERENCES public.task_submissions(id,runner_operation_id),
    CHECK ((lease_token IS NULL) = (lease_until IS NULL)),
    CHECK ((status='DISPATCHING') = (lease_token IS NOT NULL)),
    CHECK (lease_until IS NULL OR lease_until > updated_at),
    CHECK (status <> 'RETRY' OR next_attempt_at IS NOT NULL)
);
CREATE INDEX runner_jobs_due ON public.runner_jobs(COALESCE(next_attempt_at,created_at),submission_id) WHERE status IN ('PENDING','RETRY');
CREATE INDEX runner_jobs_expired ON public.runner_jobs(lease_until,submission_id) WHERE status='DISPATCHING';

CREATE TABLE public.assessment_manual_reviews (
    id uuid PRIMARY KEY,
    session_id uuid NOT NULL,
    reviewer_identity_id uuid NOT NULL,
    feedback text NOT NULL,
    version bigint NOT NULL CHECK (version=1),
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL CHECK (updated_at=created_at),
    create_request_id uuid NOT NULL UNIQUE,
    create_request_hash text NOT NULL CHECK (btrim(create_request_hash) <> ''),
    UNIQUE(session_id,reviewer_identity_id),
    UNIQUE(session_id,id),
    FOREIGN KEY(session_id,reviewer_identity_id) REFERENCES public.session_reviewers(session_id,reviewer_identity_id)
);
CREATE TABLE public.review_scores (
    review_id uuid NOT NULL REFERENCES public.assessment_manual_reviews(id),
    criterion_key text NOT NULL CHECK (criterion_key ~ '^[a-z][a-z0-9_]*$'),
    score integer NOT NULL CHECK (score BETWEEN 0 AND 10000),
    PRIMARY KEY(review_id,criterion_key)
);
CREATE TABLE public.evaluation_submissions (
    session_id uuid NOT NULL REFERENCES public.assessment_sessions(id),
    submission_id uuid NOT NULL,
    position integer NOT NULL CHECK (position >= 0),
    PRIMARY KEY(session_id,submission_id),
    UNIQUE(session_id,position),
    FOREIGN KEY(session_id,submission_id) REFERENCES public.task_submissions(session_id,id)
);
CREATE TABLE public.evaluation_reviews (
    session_id uuid NOT NULL REFERENCES public.assessment_sessions(id),
    review_id uuid NOT NULL,
    position integer NOT NULL CHECK (position >= 0),
    PRIMARY KEY(session_id,review_id),
    UNIQUE(session_id,position),
    FOREIGN KEY(session_id,review_id) REFERENCES public.assessment_manual_reviews(session_id,id)
);

-- +goose StatementBegin
CREATE FUNCTION public.protect_published_revision() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF OLD.status='PUBLISHED' THEN
        RAISE EXCEPTION 'published assessment revision is immutable' USING ERRCODE='23514';
    END IF;
    IF TG_OP='DELETE' THEN RETURN OLD; END IF;
    RETURN NEW;
END;
$$;
-- +goose StatementEnd
CREATE TRIGGER protect_published_revision BEFORE UPDATE OR DELETE ON public.template_revisions
FOR EACH ROW EXECUTE FUNCTION public.protect_published_revision();

-- +goose StatementBegin
CREATE FUNCTION public.protect_revision_children() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE parent_status text;
BEGIN
    IF TG_OP <> 'INSERT' THEN
        SELECT status INTO parent_status FROM public.template_revisions WHERE id=OLD.revision_id FOR UPDATE;
        IF parent_status='PUBLISHED' THEN
            RAISE EXCEPTION 'published assessment tasks and rubric are immutable' USING ERRCODE='23514';
        END IF;
    END IF;
    IF TG_OP <> 'DELETE' THEN
        SELECT status INTO parent_status FROM public.template_revisions WHERE id=NEW.revision_id FOR UPDATE;
        IF parent_status='PUBLISHED' THEN
            RAISE EXCEPTION 'published assessment tasks and rubric are immutable' USING ERRCODE='23514';
        END IF;
        RETURN NEW;
    END IF;
    RETURN OLD;
END;
$$;
-- +goose StatementEnd
CREATE TRIGGER protect_revision_tasks BEFORE INSERT OR UPDATE OR DELETE ON public.assessment_tasks
FOR EACH ROW EXECUTE FUNCTION public.protect_revision_children();
CREATE TRIGGER protect_revision_criteria BEFORE INSERT OR UPDATE OR DELETE ON public.revision_criteria
FOR EACH ROW EXECUTE FUNCTION public.protect_revision_children();

-- +goose Down

DROP TABLE public.evaluation_reviews;
DROP TABLE public.evaluation_submissions;
DROP TABLE public.review_scores;
DROP TABLE public.assessment_manual_reviews;
DROP TABLE public.runner_jobs;
DROP TABLE public.task_submissions;
DROP TABLE public.session_reviewers;
DROP TABLE public.assessment_sessions;
DROP TABLE public.assessment_tasks;
DROP TABLE public.revision_criteria;
DROP TABLE public.template_revisions;
DROP FUNCTION public.protect_revision_children();
DROP FUNCTION public.protect_published_revision();
DROP TABLE public.assessment_templates;
