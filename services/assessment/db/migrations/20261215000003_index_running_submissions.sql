-- +goose Up

CREATE INDEX task_submissions_running_page
    ON public.task_submissions(created_at DESC,id DESC)
    WHERE status IN ('PENDING','RUNNING');

-- +goose Down

DROP INDEX public.task_submissions_running_page;
