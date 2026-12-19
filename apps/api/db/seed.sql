-- Seed data for local development. Runs after init.sql every time the
-- database container starts fresh, through seed.sh, which passes the users'
-- password in as :seed_password (from SEED_USER_PASSWORD) so it is never
-- stored here. It is hashed with bcrypt, the same as the API uses.

CREATE EXTENSION IF NOT EXISTS pgcrypto;

INSERT INTO roles (name, description) VALUES
    ('Admin', 'Full access'),
    ('Project Manager', 'Manages projects and their teams'),
    ('Dev', 'Developer'),
    ('Intern', 'Intern');

INSERT INTO users (username, email, password, names, last_names) VALUES
    ('admin', 'admin@podloom.com', crypt(:'seed_password', gen_salt('bf', 10)), 'Admin', 'PodLoom'),
    ('projectmanager', 'projectmanager@podloom.com', crypt(:'seed_password', gen_salt('bf', 10)), 'Project Manager', 'PodLoom'),
    ('dev', 'dev@podloom.com', crypt(:'seed_password', gen_salt('bf', 10)), 'Dev', 'PodLoom'),
    ('intern', 'intern@podloom.com', crypt(:'seed_password', gen_salt('bf', 10)), 'Intern', 'PodLoom');

INSERT INTO user_roles (user_id, role_id)
SELECT u.id, r.id
FROM (VALUES
    ('admin', 'Admin'),
    ('projectmanager', 'Project Manager'),
    ('dev', 'Dev'),
    ('intern', 'Intern')
) AS seed(username, role_name)
JOIN users u ON u.username = seed.username
JOIN roles r ON r.name = seed.role_name;
