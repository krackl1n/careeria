-- +goose Up
ALTER TABLE public.send_operation_reservations
    DROP CONSTRAINT send_operation_reservations_check1;
ALTER TABLE public.send_operation_reservations
    ADD CONSTRAINT send_operation_reservations_receipt_check CHECK (
        (status IN ('PENDING','RELEASED') AND binding_id IS NULL AND file_name IS NULL AND size_bytes IS NULL AND mime_type IS NULL AND confirmed_at IS NULL)
        OR (status IN ('BOUND','RELEASED') AND binding_id IS NOT NULL AND file_name IS NOT NULL AND size_bytes IS NOT NULL AND mime_type IS NOT NULL AND confirmed_at IS NOT NULL)
    );

-- +goose Down
ALTER TABLE public.send_operation_reservations
    DROP CONSTRAINT send_operation_reservations_receipt_check;
ALTER TABLE public.send_operation_reservations
    ADD CONSTRAINT send_operation_reservations_check1 CHECK (
        (status = 'PENDING' AND binding_id IS NULL AND file_name IS NULL AND size_bytes IS NULL AND mime_type IS NULL AND confirmed_at IS NULL)
        OR (status IN ('BOUND','RELEASED') AND binding_id IS NOT NULL AND file_name IS NOT NULL AND size_bytes IS NOT NULL AND mime_type IS NOT NULL AND confirmed_at IS NOT NULL)
    );
