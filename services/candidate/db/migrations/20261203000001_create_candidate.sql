-- +goose Up
CREATE TABLE public.candidate_profiles (
 id uuid PRIMARY KEY, identity_id uuid NOT NULL UNIQUE,
 display_name text NOT NULL CHECK(btrim(display_name)<>'' AND char_length(display_name)<=200),
 headline text NOT NULL DEFAULT '' CHECK(char_length(headline)<=300),
 about text NOT NULL DEFAULT '' CHECK(char_length(about)<=10000),
 location text NOT NULL DEFAULT '' CHECK(char_length(location)<=300), timezone text NOT NULL DEFAULT '',
 lifecycle text NOT NULL CHECK(lifecycle IN ('ACTIVE','ARCHIVED')),
 search_status text NOT NULL CHECK(search_status IN ('NOT_LOOKING','OPEN_TO_WORK','OPEN_TO_OFFERS')),
 visibility text NOT NULL CHECK(visibility IN ('PRIVATE','RECRUITERS')),
 contact_visibility text NOT NULL CHECK(contact_visibility IN ('HIDDEN','AUTHORIZED_RECRUITERS')),
version bigint NOT NULL CHECK(version>0), created_at timestamptz NOT NULL, updated_at timestamptz NOT NULL CHECK(updated_at>=created_at),
create_request_id uuid NOT NULL UNIQUE, create_request_hash text NOT NULL CHECK(btrim(create_request_hash)<>''),
 CHECK(lifecycle<>'ARCHIVED' OR (visibility='PRIVATE' AND contact_visibility='HIDDEN' AND search_status='NOT_LOOKING'))
);
CREATE INDEX ON public.candidate_profiles(created_at DESC,id DESC) WHERE lifecycle='ACTIVE' AND visibility='RECRUITERS';
CREATE TABLE public.candidate_profile_links (
 id uuid PRIMARY KEY, candidate_id uuid NOT NULL REFERENCES public.candidate_profiles(id),
 label text NOT NULL CHECK(btrim(label)<>'' AND char_length(label)<=100),
 url text NOT NULL CHECK(url ~ '^https?://' AND char_length(url)<=2048),
 position integer NOT NULL CHECK(position>=0 AND position<10), UNIQUE(candidate_id,position)
);
CREATE TABLE public.work_experiences (id uuid PRIMARY KEY,candidate_id uuid NOT NULL REFERENCES public.candidate_profiles(id),company_name text NOT NULL CHECK(btrim(company_name)<>''), company_id uuid, title text NOT NULL CHECK(btrim(title)<>''), description text NOT NULL DEFAULT '', started_on date NOT NULL, ended_on date,version bigint NOT NULL CHECK(version>0), created_at timestamptz NOT NULL, updated_at timestamptz NOT NULL CHECK(updated_at>=created_at),create_request_id uuid NOT NULL UNIQUE, create_request_hash text NOT NULL CHECK(btrim(create_request_hash)<>''),CHECK(ended_on IS NULL OR started_on IS NULL OR ended_on>=started_on));
CREATE INDEX ON public.work_experiences(candidate_id,started_on DESC,id);
CREATE TABLE public.educations (id uuid PRIMARY KEY,candidate_id uuid NOT NULL REFERENCES public.candidate_profiles(id),institution text NOT NULL CHECK(btrim(institution)<>''), program text NOT NULL DEFAULT '', degree text NOT NULL DEFAULT '', field_of_study text NOT NULL DEFAULT '', started_on date, ended_on date,version bigint NOT NULL CHECK(version>0), created_at timestamptz NOT NULL, updated_at timestamptz NOT NULL CHECK(updated_at>=created_at),create_request_id uuid NOT NULL UNIQUE, create_request_hash text NOT NULL CHECK(btrim(create_request_hash)<>''),CHECK(ended_on IS NULL OR started_on IS NULL OR ended_on>=started_on));
CREATE INDEX ON public.educations(candidate_id,started_on DESC,id);
CREATE TABLE public.candidate_skill_sets(candidate_id uuid PRIMARY KEY REFERENCES public.candidate_profiles(id),version bigint NOT NULL CHECK(version>0), created_at timestamptz NOT NULL, updated_at timestamptz NOT NULL CHECK(updated_at>=created_at));
CREATE TABLE public.candidate_skills(candidate_id uuid NOT NULL REFERENCES public.candidate_skill_sets(candidate_id),
 skill_key text NOT NULL CHECK(btrim(skill_key)<>'' AND skill_key=lower(btrim(skill_key))),display_name text NOT NULL CHECK(btrim(display_name)<>''),
 self_assessed_level text NOT NULL DEFAULT '' CHECK(self_assessed_level IN ('','BEGINNER','INTERMEDIATE','ADVANCED','EXPERT')),PRIMARY KEY(candidate_id,skill_key));
-- +goose StatementBegin
CREATE FUNCTION public.candidate_valid_list(items text[]) RETURNS boolean LANGUAGE sql IMMUTABLE STRICT AS $$
 SELECT cardinality(items)<=20 AND NOT EXISTS(SELECT 1 FROM unnest(items) x WHERE x IS NULL OR btrim(x)='' OR x<>btrim(x) OR char_length(x)>200)
 AND cardinality(items)=(SELECT count(DISTINCT lower(x)) FROM unnest(items) x)
$$;
-- +goose StatementEnd
CREATE TABLE public.career_preferences(candidate_id uuid PRIMARY KEY REFERENCES public.candidate_profiles(id),
desired_roles text[] NOT NULL DEFAULT '{}' CHECK(public.candidate_valid_list(desired_roles)),
seniority_levels text[] NOT NULL DEFAULT '{}' CHECK(public.candidate_valid_list(seniority_levels)),
employment_types text[] NOT NULL DEFAULT '{}' CHECK(public.candidate_valid_list(employment_types)),
work_formats text[] NOT NULL DEFAULT '{}' CHECK(public.candidate_valid_list(work_formats)),
preferred_locations text[] NOT NULL DEFAULT '{}' CHECK(public.candidate_valid_list(preferred_locations)),
willing_to_relocate boolean,compensation_min numeric(18,2) CHECK(compensation_min>=0),compensation_max numeric(18,2) CHECK(compensation_max>=0),
 compensation_currency text NOT NULL DEFAULT '' CHECK(compensation_currency='' OR compensation_currency ~ '^[A-Z]{3}$'),
 compensation_period text NOT NULL DEFAULT '' CHECK(compensation_period IN ('','HOUR','MONTH','YEAR')),
version bigint NOT NULL CHECK(version>0), created_at timestamptz NOT NULL, updated_at timestamptz NOT NULL CHECK(updated_at>=created_at),CHECK(compensation_min IS NULL OR compensation_max IS NULL OR compensation_min<=compensation_max),
 CHECK((compensation_min IS NULL AND compensation_max IS NULL) OR (compensation_currency<>'' AND compensation_period<>'')),
 CHECK(seniority_levels <@ ARRAY['INTERN','JUNIOR','MIDDLE','SENIOR','LEAD']::text[]),
 CHECK(employment_types <@ ARRAY['FULL_TIME','PART_TIME','CONTRACT','INTERNSHIP']::text[]),
 CHECK(work_formats <@ ARRAY['OFFICE','REMOTE','HYBRID']::text[])
);
CREATE TABLE public.resumes(id uuid PRIMARY KEY,candidate_id uuid NOT NULL REFERENCES public.candidate_profiles(id),
 title text NOT NULL CHECK(btrim(title)<>'' AND char_length(title)<=200),language text NOT NULL DEFAULT '' CHECK(char_length(language)<=35),
 lifecycle text NOT NULL CHECK(lifecycle IN ('ACTIVE','DELETED')),active_version_id uuid,
version bigint NOT NULL CHECK(version>0), created_at timestamptz NOT NULL, updated_at timestamptz NOT NULL CHECK(updated_at>=created_at),create_request_id uuid NOT NULL UNIQUE, create_request_hash text NOT NULL CHECK(btrim(create_request_hash)<>''),UNIQUE(candidate_id,id),CHECK(lifecycle<>'DELETED' OR active_version_id IS NULL));
CREATE INDEX ON public.resumes(candidate_id,created_at DESC,id DESC);
CREATE TABLE public.resume_versions(id uuid PRIMARY KEY,resume_id uuid NOT NULL REFERENCES public.resumes(id),
 ordinal integer NOT NULL CHECK(ordinal>0),operation_id uuid NOT NULL UNIQUE,request_hash text NOT NULL CHECK(btrim(request_hash)<>''),
 file_id uuid UNIQUE,status text NOT NULL CHECK(status IN ('UPLOADING','CHECKING','READY','REJECTED','EXPIRED','CANCELLED')),
 original_filename text NOT NULL CHECK(btrim(original_filename)<>'' AND char_length(original_filename)<=255),
 verified_mime_type text,verified_size_bytes bigint,verified_checksum text,ready_at timestamptz,
version bigint NOT NULL CHECK(version>0), created_at timestamptz NOT NULL, updated_at timestamptz NOT NULL CHECK(updated_at>=created_at),UNIQUE(resume_id,ordinal),UNIQUE(resume_id,id),
 CHECK(status<>'CHECKING' OR file_id IS NOT NULL),
 CHECK((status='READY' AND file_id IS NOT NULL AND verified_mime_type IS NOT NULL AND btrim(verified_mime_type)<>'' AND verified_size_bytes IS NOT NULL AND verified_size_bytes>0 AND verified_checksum IS NOT NULL AND btrim(verified_checksum)<>'' AND ready_at IS NOT NULL AND ready_at>=created_at AND ready_at<=updated_at)
 OR (status<>'READY' AND verified_mime_type IS NULL AND verified_size_bytes IS NULL AND verified_checksum IS NULL AND ready_at IS NULL))
);
ALTER TABLE public.resumes ADD CONSTRAINT resume_active_version_fk FOREIGN KEY(id,active_version_id) REFERENCES public.resume_versions(resume_id,id) DEFERRABLE INITIALLY DEFERRED;
CREATE INDEX ON public.resume_versions(status,updated_at,id);
CREATE TABLE public.candidate_resume_preferences(candidate_id uuid PRIMARY KEY REFERENCES public.candidate_profiles(id),primary_resume_id uuid,
version bigint NOT NULL CHECK(version>0), created_at timestamptz NOT NULL, updated_at timestamptz NOT NULL CHECK(updated_at>=created_at),FOREIGN KEY(candidate_id,primary_resume_id) REFERENCES public.resumes(candidate_id,id) DEFERRABLE INITIALLY DEFERRED);
CREATE TABLE public.resume_cleanup_jobs(id uuid PRIMARY KEY,resume_version_id uuid NOT NULL UNIQUE REFERENCES public.resume_versions(id),
 operation_id uuid NOT NULL UNIQUE,file_id uuid,reason text NOT NULL CHECK(btrim(reason)<>''),
 status text NOT NULL DEFAULT 'PENDING' CHECK(status IN ('PENDING','PROCESSING','DONE')),
 attempts integer NOT NULL DEFAULT 0 CHECK(attempts>=0),next_attempt_at timestamptz,lease_token uuid,lease_until timestamptz,last_error text,
 created_at timestamptz NOT NULL,updated_at timestamptz NOT NULL,
 CHECK((status='PROCESSING' AND lease_token IS NOT NULL AND lease_until IS NOT NULL) OR (status<>'PROCESSING' AND lease_token IS NULL AND lease_until IS NULL))
);
CREATE INDEX ON public.resume_cleanup_jobs(status,next_attempt_at,lease_until);
-- +goose Down
DROP TABLE public.resume_cleanup_jobs;
DROP TABLE public.candidate_resume_preferences;
ALTER TABLE public.resumes DROP CONSTRAINT resume_active_version_fk;
DROP TABLE public.resume_versions;
DROP TABLE public.resumes;
DROP TABLE public.career_preferences;
DROP FUNCTION public.candidate_valid_list(text[]);
DROP TABLE public.candidate_skills;
DROP TABLE public.candidate_skill_sets;
DROP TABLE public.educations;
DROP TABLE public.work_experiences;
DROP TABLE public.candidate_profile_links;
DROP TABLE public.candidate_profiles;
