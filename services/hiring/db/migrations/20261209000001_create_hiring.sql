-- +goose Up

CREATE TABLE public.applications (
 id uuid PRIMARY KEY,
 vacancy_id uuid NOT NULL,
 candidate_id uuid NOT NULL,
 current_stage text NOT NULL CHECK (current_stage IN ('APPLIED','SCREENING','TECH_ASSESSMENT','INTERVIEW','OFFER_PENDING','OFFER_ACCEPTED','HIRED','REJECTED','WITHDRAWN')),
 version bigint NOT NULL CHECK (version>0),
 created_at timestamptz NOT NULL,
 updated_at timestamptz NOT NULL CHECK (updated_at>=created_at)
);

CREATE UNIQUE INDEX ux_applications_active
 ON public.applications (candidate_id,vacancy_id)
 WHERE current_stage NOT IN ('HIRED','REJECTED','WITHDRAWN');
CREATE INDEX ix_applications_vacancy ON public.applications (vacancy_id,created_at,id);

CREATE TABLE public.stage_transitions (
 id uuid PRIMARY KEY,
 application_id uuid NOT NULL REFERENCES public.applications(id),
 ordinal bigint NOT NULL CHECK (ordinal>0),
 from_stage text CHECK (from_stage IN ('APPLIED','SCREENING','TECH_ASSESSMENT','INTERVIEW','OFFER_PENDING','OFFER_ACCEPTED','HIRED','REJECTED','WITHDRAWN')),
 to_stage text NOT NULL CHECK (to_stage IN ('APPLIED','SCREENING','TECH_ASSESSMENT','INTERVIEW','OFFER_PENDING','OFFER_ACCEPTED','HIRED','REJECTED','WITHDRAWN')),
 actor_id uuid NOT NULL,
 reason text NOT NULL,
 occurred_at timestamptz NOT NULL,
 UNIQUE (application_id,ordinal),
 CHECK ((ordinal=1 AND from_stage IS NULL AND to_stage='APPLIED') OR (ordinal>1 AND from_stage IS NOT NULL))
);

CREATE TABLE public.interviews (
 id uuid PRIMARY KEY,
 application_id uuid NOT NULL REFERENCES public.applications(id),
 interview_type text NOT NULL CHECK (interview_type IN ('SCREENING','TECHNICAL','SYSTEM_DESIGN','BEHAVIORAL','BAR_RAISER','EXECUTIVE')),
 meeting_format text NOT NULL CHECK (meeting_format IN ('ONLINE_LIVEKIT','ONSITE','EXTERNAL_LINK')),
 status text NOT NULL CHECK (status IN ('SCHEDULED','COMPLETED','CANCELLED')),
 scheduled_start_at timestamptz NOT NULL,
 scheduled_end_at timestamptz NOT NULL CHECK (scheduled_end_at>scheduled_start_at),
 meeting_room_url text NOT NULL,
 version bigint NOT NULL CHECK (version>0),
 created_at timestamptz NOT NULL,
 updated_at timestamptz NOT NULL CHECK (updated_at>=created_at)
);
CREATE INDEX ix_interviews_application ON public.interviews (application_id,status,created_at,id);

CREATE TABLE public.interview_participants (
 interview_id uuid NOT NULL REFERENCES public.interviews(id),
 identity_id uuid NOT NULL,
 role text NOT NULL CHECK (role IN ('LEAD_INTERVIEWER','INTERVIEWER','HIRING_MANAGER','RECRUITER','BAR_RAISER','OBSERVER','CANDIDATE')),
 PRIMARY KEY (interview_id,identity_id)
);

CREATE TABLE public.interview_feedback (
 interview_id uuid NOT NULL,
 author_id uuid NOT NULL,
 score integer NOT NULL CHECK (score BETWEEN 1 AND 5),
 notes text NOT NULL,
 submitted_at timestamptz NOT NULL,
 PRIMARY KEY (interview_id,author_id),
 FOREIGN KEY (interview_id,author_id) REFERENCES public.interview_participants(interview_id,identity_id)
);

CREATE TABLE public.job_offers (
 id uuid PRIMARY KEY,
 application_id uuid NOT NULL REFERENCES public.applications(id),
 compensation bigint NOT NULL CHECK (compensation>0),
 currency text NOT NULL CHECK (currency ~ '^[A-Z]{3}$'),
 grade text NOT NULL CHECK (length(btrim(grade))>0),
 status text NOT NULL CHECK (status IN ('DRAFT','SENT','ACCEPTED','DECLINED','EXPIRED','REVOKED')),
 expires_at timestamptz NOT NULL,
 version bigint NOT NULL CHECK (version>0),
 created_at timestamptz NOT NULL,
 updated_at timestamptz NOT NULL CHECK (updated_at>=created_at)
);
CREATE UNIQUE INDEX ux_job_offers_active ON public.job_offers(application_id) WHERE status IN ('DRAFT','SENT');
CREATE INDEX ix_job_offers_application ON public.job_offers(application_id,created_at DESC,id DESC);
CREATE INDEX ix_job_offers_expiration ON public.job_offers(expires_at,id) WHERE status='SENT';

-- +goose Down

DROP TABLE public.job_offers;
DROP TABLE public.interview_feedback;
DROP TABLE public.interview_participants;
DROP TABLE public.interviews;
DROP TABLE public.stage_transitions;
DROP TABLE public.applications;
