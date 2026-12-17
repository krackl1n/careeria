-- +goose Up
ALTER TABLE public.template_revisions
    ADD CONSTRAINT notification_supported_channel CHECK (channel IN ('IN_APP', 'EMAIL')) NOT VALID;

INSERT INTO public.template_revisions
    (id, template_id, revision, channel, locale, subject_template, body_template, status, version, created_at)
SELECT mapping.email_id, r.template_id, r.revision, 'EMAIL', r.locale,
       r.subject_template, r.body_template, 'PUBLISHED', 2, now()
FROM public.template_revisions r
JOIN (VALUES
    ('07267fad-cf79-4736-94bd-93063cc1c201'::uuid, '07267fad-cf79-4736-94bd-93063cc1c301'::uuid),
    ('07267fad-cf79-4736-94bd-93063cc1c202'::uuid, '07267fad-cf79-4736-94bd-93063cc1c302'::uuid),
    ('07267fad-cf79-4736-94bd-93063cc1c203'::uuid, '07267fad-cf79-4736-94bd-93063cc1c303'::uuid),
    ('07267fad-cf79-4736-94bd-93063cc1c204'::uuid, '07267fad-cf79-4736-94bd-93063cc1c304'::uuid),
    ('07267fad-cf79-4736-94bd-93063cc1c205'::uuid, '07267fad-cf79-4736-94bd-93063cc1c305'::uuid)
) AS mapping(in_app_id, email_id) ON r.id=mapping.in_app_id
ON CONFLICT (id) DO NOTHING;

-- +goose Down
ALTER TABLE public.template_revisions DROP CONSTRAINT notification_supported_channel;
