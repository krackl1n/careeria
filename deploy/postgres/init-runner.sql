\getenv runner_password RUNNER_DATABASE_PASSWORD
SELECT 'CREATE ROLE assessment_runner LOGIN'
WHERE NOT EXISTS (SELECT FROM pg_roles WHERE rolname='assessment_runner')
\gexec
ALTER ROLE assessment_runner PASSWORD :'runner_password';
SELECT 'CREATE DATABASE runner OWNER assessment_runner'
WHERE NOT EXISTS (SELECT FROM pg_database WHERE datname='runner')
\gexec
