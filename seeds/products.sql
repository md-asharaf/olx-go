INSERT INTO products (id, title, description, price, city, status)
VALUES
    ('4ebf1432-bfb9-4c62-9a7a-f173f0158e01', 'Samsung Galaxy S22', '128 GB, good condition, includes original box and charger.', 28500, 'Mumbai', 'active'),
    ('5fc04433-3c7c-4c34-84d0-582b81208e02', 'Solid wood study table', 'Sturdy teak study table with two drawers.', 6500, 'Pune', 'active'),
    ('60d15544-4d8d-4d45-95e1-693c92319f03', 'Honda Activa 6G', '2022 model, single owner, regularly serviced.', 62000, 'Bengaluru', 'active'),
    ('71e26655-5e9e-4e56-a6f2-7a4da342a004', 'Two-seater fabric sofa', 'Compact grey sofa in good condition.', 9000, 'Hyderabad', 'active'),
    ('82f37766-6faf-4f67-b703-8b5eb453b105', 'Canon EOS 1500D camera', 'Includes 18-55 mm lens, battery, and camera bag.', 24000, 'Delhi', 'active')
ON CONFLICT (id)
    DO NOTHING;

