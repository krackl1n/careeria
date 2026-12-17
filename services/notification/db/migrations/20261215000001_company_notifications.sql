-- +goose Up
INSERT INTO public.notification_templates (id, template_key, status, version, created_at, updated_at)
VALUES
    ('07267fad-cf79-4736-94bd-93063cc1c101', 'company.invitation', 'ACTIVE', 1, now(), now()),
    ('07267fad-cf79-4736-94bd-93063cc1c102', 'company.role_changed', 'ACTIVE', 1, now(), now()),
    ('07267fad-cf79-4736-94bd-93063cc1c103', 'company.suspended', 'ACTIVE', 1, now(), now()),
    ('07267fad-cf79-4736-94bd-93063cc1c104', 'company.restored', 'ACTIVE', 1, now(), now()),
    ('07267fad-cf79-4736-94bd-93063cc1c105', 'company.removed', 'ACTIVE', 1, now(), now())
ON CONFLICT (id) DO UPDATE SET status='ACTIVE', version=notification_templates.version+1, updated_at=now();

INSERT INTO public.template_revisions (id, template_id, revision, channel, locale, subject_template, body_template, status, version, created_at)
VALUES
    ('07267fad-cf79-4736-94bd-93063cc1c201', '07267fad-cf79-4736-94bd-93063cc1c101', 1, 'IN_APP', 'ru',
     'Приглашение в компанию', 'Вас пригласили в компанию {{.company_id}} на роль {{.role}}. Номер приглашения {{.invitation_id}}.', 'PUBLISHED', 2, now()),
    ('07267fad-cf79-4736-94bd-93063cc1c202', '07267fad-cf79-4736-94bd-93063cc1c102', 1, 'IN_APP', 'ru',
     'Новая роль в компании', 'Ваша роль в компании {{.company_id}} изменена на {{.role}}.', 'PUBLISHED', 2, now()),
    ('07267fad-cf79-4736-94bd-93063cc1c203', '07267fad-cf79-4736-94bd-93063cc1c103', 1, 'IN_APP', 'ru',
     'Участие в компании приостановлено', 'Ваше участие в компании {{.company_id}} приостановлено.', 'PUBLISHED', 2, now()),
    ('07267fad-cf79-4736-94bd-93063cc1c204', '07267fad-cf79-4736-94bd-93063cc1c104', 1, 'IN_APP', 'ru',
     'Участие в компании восстановлено', 'Ваше участие в компании {{.company_id}} восстановлено.', 'PUBLISHED', 2, now()),
    ('07267fad-cf79-4736-94bd-93063cc1c205', '07267fad-cf79-4736-94bd-93063cc1c105', 1, 'IN_APP', 'ru',
     'Участие в компании завершено', 'Ваше участие в компании {{.company_id}} завершено.', 'PUBLISHED', 2, now())
ON CONFLICT (id) DO NOTHING;

-- +goose Down
UPDATE public.notification_templates
SET status='ARCHIVED', version=version+1, updated_at=now()
WHERE id IN (
    '07267fad-cf79-4736-94bd-93063cc1c101',
    '07267fad-cf79-4736-94bd-93063cc1c102',
    '07267fad-cf79-4736-94bd-93063cc1c103',
    '07267fad-cf79-4736-94bd-93063cc1c104',
    '07267fad-cf79-4736-94bd-93063cc1c105'
);
