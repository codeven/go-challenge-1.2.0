INSERT INTO product_categories (code, name) VALUES
('CAT001', 'Clothing'),
('CAT002', 'Shoes'),
('CAT003', 'Accessories');

UPDATE products
SET category_id = (SELECT id FROM product_categories WHERE code = 'CAT001')
WHERE code IN ('PROD001', 'PROD004', 'PROD007');

UPDATE products
SET category_id = (SELECT id FROM product_categories WHERE code = 'CAT002')
WHERE code IN ('PROD002', 'PROD006');

UPDATE products
SET category_id = (SELECT id FROM product_categories WHERE code = 'CAT003')
WHERE code IN ('PROD003', 'PROD005', 'PROD008');
