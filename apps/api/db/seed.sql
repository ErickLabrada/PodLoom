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

-- Permissions exist only here: the API and the UI can assign them to roles
-- and users but never create, rename or delete one. Add new ones to this list
-- (development only).
INSERT INTO permissions (name, description) VALUES
    ('users:read', 'List and view users'),
    ('users:create', 'Create users'),
    ('users:update', 'Change the roles and permissions of users'),
    ('users:delete', 'Delete users'),
    ('roles:read', 'List and view roles'),
    ('roles:create', 'Create roles'),
    ('roles:update', 'Rename roles and change their permissions'),
    ('roles:delete', 'Delete roles'),
    ('permissions:read', 'List the available permissions');

-- Admin is the system role: it always holds every permission.
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r
CROSS JOIN permissions p
WHERE r.name = 'Admin';
