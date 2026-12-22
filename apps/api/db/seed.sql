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
    ('permissions:read', 'List the available permissions'),
    ('projects:read', 'View the projects one manages or belongs to'),
    ('projects:create', 'Create projects'),
    ('projects:manage', 'Be a project manager and edit the projects one manages'),
    ('projects:admin', 'View and edit every project, choose managers and delete projects'),
    ('cards:move', 'Move cards on the boards of one''s projects'),
    ('cards:comment', 'Comment on the cards of one''s projects'),
    ('cards:commit', 'Add commits to the cards one is assigned to'),
    ('reviews:perform', 'Be picked to review cards in one''s projects');

-- Admin is the system role: it always holds every permission.
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r
CROSS JOIN permissions p
WHERE r.name = 'Admin';

INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM (VALUES
    ('Project Manager', 'projects:read'),
    ('Project Manager', 'projects:create'),
    ('Project Manager', 'projects:manage'),
    ('Project Manager', 'cards:move'),
    ('Project Manager', 'cards:comment'),
    ('Dev', 'projects:read'),
    ('Dev', 'cards:move'),
    ('Dev', 'cards:comment'),
    ('Dev', 'cards:commit'),
    ('Dev', 'reviews:perform'),
    ('Intern', 'projects:read'),
    ('Intern', 'cards:move')
) AS seed(role_name, permission_name)
JOIN roles r ON r.name = seed.role_name
JOIN permissions p ON p.name = seed.permission_name;

-- The questions of every review, shared by all projects.
INSERT INTO review_section_templates (title, position) VALUES
    ('Requirements', 1),
    ('Code quality', 2),
    ('Tests', 3),
    ('Security', 4);

INSERT INTO review_question_templates (section_id, question, position)
SELECT s.id, seed.question, seed.position
FROM (VALUES
    ('Requirements', 1, 'The change does everything the card''s description asks for.'),
    ('Requirements', 2, 'The change does nothing the card didn''t ask for.'),
    ('Requirements', 3, 'Edge cases and invalid input are handled.'),
    ('Requirements', 4, 'The user sees a clear message when something goes wrong.'),
    ('Code quality', 1, 'The code follows the project''s structure and naming.'),
    ('Code quality', 2, 'The code is easy to read without extra explanation.'),
    ('Code quality', 3, 'There is no duplicated, unused or commented-out code.'),
    ('Code quality', 4, 'Errors are handled and never silently ignored.'),
    ('Tests', 1, 'New behavior is covered by tests.'),
    ('Tests', 2, 'The tests check failures as well as the normal case.'),
    ('Tests', 3, 'All tests pass, old ones included.'),
    ('Security', 1, 'Permissions are checked on the server for every new action.'),
    ('Security', 2, 'User input is validated on the server.'),
    ('Security', 3, 'No passwords, keys or private data are in the code, the logs or the responses.')
) AS seed(section, position, question)
JOIN review_section_templates s ON s.title = seed.section;
