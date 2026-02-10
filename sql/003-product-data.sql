-- Insert 8 products
INSERT INTO products (code, price, created_at, updated_at) VALUES
('PROD001', 10.99, '2025-03-15 10:23:45', '2025-08-22 14:30:12'),
('PROD002', 12.49, '2025-04-20 09:15:30', NULL),
('PROD003', 8.75, '2025-05-10 16:42:18', '2025-11-05 11:20:45'),
('PROD004', 15.00, '2025-06-08 14:30:22', '2025-12-15 09:45:30'),
('PROD005', 22.99, '2025-07-12 11:05:40', NULL),
('PROD006', 5.50, '2025-08-25 13:22:15', '2026-01-10 16:30:20'),
('PROD007', 18.20, '2025-09-18 08:45:55', NULL),
('PROD008', 9.99, '2025-10-22 15:18:30', '2026-02-01 10:15:45');

-- Insert variants for each product using product code to look up product_id

-- Product 1: 3 variants
INSERT INTO product_variants (product_id, name, sku, price) VALUES
((SELECT id FROM products WHERE code = 'PROD001'), 'Variant A', 'SKU001A', 11.99),
((SELECT id FROM products WHERE code = 'PROD001'), 'Variant B', 'SKU001B', NULL),
((SELECT id FROM products WHERE code = 'PROD001'), 'Variant C', 'SKU001C', NULL);

-- Product 2: 2 variants
INSERT INTO product_variants (product_id, name, sku, price) VALUES
((SELECT id FROM products WHERE code = 'PROD002'), 'Variant A', 'SKU002A', NULL),
((SELECT id FROM products WHERE code = 'PROD002'), 'Variant B', 'SKU002B', NULL);

-- Product 3: 1 variant
INSERT INTO product_variants (product_id, name, sku, price) VALUES
((SELECT id FROM products WHERE code = 'PROD003'), 'Variant A', 'SKU003A', 8.99);

-- Product 4: 4 variants
INSERT INTO product_variants (product_id, name, sku, price) VALUES
((SELECT id FROM products WHERE code = 'PROD004'), 'Variant A', 'SKU004A', 15.50),
((SELECT id FROM products WHERE code = 'PROD004'), 'Variant B', 'SKU004B', 16.00),
((SELECT id FROM products WHERE code = 'PROD004'), 'Variant C', 'SKU004C', NULL),
((SELECT id FROM products WHERE code = 'PROD004'), 'Variant D', 'SKU004D', 16.99);

-- Product 5: 6 variants
INSERT INTO product_variants (product_id, name, sku, price) VALUES
((SELECT id FROM products WHERE code = 'PROD005'), 'Variant A', 'SKU005A', 23.99),
((SELECT id FROM products WHERE code = 'PROD005'), 'Variant B', 'SKU005B', NULL),
((SELECT id FROM products WHERE code = 'PROD005'), 'Variant C', 'SKU005C', NULL),
((SELECT id FROM products WHERE code = 'PROD005'), 'Variant D', 'SKU005D', 22.99),
((SELECT id FROM products WHERE code = 'PROD005'), 'Variant E', 'SKU005E', 23.49),
((SELECT id FROM products WHERE code = 'PROD005'), 'Variant F', 'SKU005F', NULL);

-- Product 6: 2 variants
-- No variants for this product

-- Product 7: 5 variants
INSERT INTO product_variants (product_id, name, sku, price) VALUES
((SELECT id FROM products WHERE code = 'PROD007'), 'Variant A', 'SKU007A', NULL),
((SELECT id FROM products WHERE code = 'PROD007'), 'Variant B', 'SKU007B', NULL),
((SELECT id FROM products WHERE code = 'PROD007'), 'Variant C', 'SKU007C', NULL),
((SELECT id FROM products WHERE code = 'PROD007'), 'Variant D', 'SKU007D', NULL),
((SELECT id FROM products WHERE code = 'PROD007'), 'Variant E', 'SKU007E', 18.75);

-- Product 8: 1 variant
INSERT INTO product_variants (product_id, name, sku, price) VALUES
((SELECT id FROM products WHERE code = 'PROD008'), 'Variant A', 'SKU008A', 10.49);
