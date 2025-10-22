INSERT INTO users (email, password_hash, role) VALUES ('demo@farmer.test','seeded','farmer') ON CONFLICT DO NOTHING;
INSERT INTO farmers (user_id, name, location) 
SELECT id, 'Demo Farmer','Demo Village' FROM users WHERE email='demo@farmer.test' LIMIT 1;
INSERT INTO products (farmer_id, name, quantity, unit, price_per_unit)
SELECT f.id, 'Demo Rice', 1000, 'kg', 20.00 FROM farmers f JOIN users u ON u.id=f.user_id WHERE u.email='demo@farmer.test' LIMIT 1;
