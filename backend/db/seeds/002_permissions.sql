INSERT INTO permissions (id, resource, action, description)
VALUES
    ('0199c000-0000-7000-8000-000000000101', 'orders', 'create', 'Create orders'),
    ('0199c000-0000-7000-8000-000000000102', 'orders', 'read', 'View orders'),
    ('0199c000-0000-7000-8000-000000000103', 'orders', 'update', 'Update orders'),
    ('0199c000-0000-7000-8000-000000000104', 'orders', 'assign', 'Assign orders to riders'),

    ('0199c000-0000-7000-8000-000000000105', 'tracking', 'read', 'View live tracking'),
    ('0199c000-0000-7000-8000-000000000106', 'tracking', 'update', 'Update rider location'),

    ('0199c000-0000-7000-8000-000000000107', 'users', 'read', 'View users'),
    ('0199c000-0000-7000-8000-000000000108', 'users', 'update', 'Update users'),

    ('0199c000-0000-7000-8000-000000000109', 'billing', 'read', 'View billing'),
    ('0199c000-0000-7000-8000-000000000110', 'billing', 'update', 'Update billing');