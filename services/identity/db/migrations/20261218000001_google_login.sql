-- +goose Up
ALTER TABLE public.sessions DROP CONSTRAINT sessions_known_authentication_methods_chk,
 ADD CONSTRAINT sessions_known_authentication_methods_chk CHECK (authenticated_methods <@ ARRAY['password','totp','webauthn','recovery_code','google']::text[]);

-- +goose Down
ALTER TABLE public.sessions DROP CONSTRAINT sessions_known_authentication_methods_chk,
 ADD CONSTRAINT sessions_known_authentication_methods_chk CHECK (authenticated_methods <@ ARRAY['password','totp','webauthn','recovery_code']::text[]);
