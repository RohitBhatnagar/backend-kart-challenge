-- migrate:up
INSERT INTO products (id, name, category, price, image)
VALUES 
  (1, 'Waffle with Berries', 'Waffle', 6.5, '{
    "thumbnail": "https://orderfoodonline.deno.dev/public/images/image-waffle-thumbnail.jpg",
    "mobile": "https://orderfoodonline.deno.dev/public/images/image-waffle-mobile.jpg",
    "tablet": "https://orderfoodonline.deno.dev/public/images/image-waffle-tablet.jpg",
    "desktop": "https://orderfoodonline.deno.dev/public/images/image-waffle-desktop.jpg"
  }'::jsonb),

  (2, 'Vanilla Bean Crème Brûlée', 'Crème Brûlée', 7, '{
    "thumbnail": "https://orderfoodonline.deno.dev/public/images/image-creme-brulee-thumbnail.jpg",
    "mobile": "https://orderfoodonline.deno.dev/public/images/image-creme-brulee-mobile.jpg",
    "tablet": "https://orderfoodonline.deno.dev/public/images/image-creme-brulee-tablet.jpg",
    "desktop": "https://orderfoodonline.deno.dev/public/images/image-creme-brulee-desktop.jpg"
  }'::jsonb),

  (3, 'Macaron Mix of Five', 'Macaron', 8, '{
    "thumbnail": "https://orderfoodonline.deno.dev/public/images/image-macaron-thumbnail.jpg",
    "mobile": "https://orderfoodonline.deno.dev/public/images/image-macaron-mobile.jpg",
    "tablet": "https://orderfoodonline.deno.dev/public/images/image-macaron-tablet.jpg",
    "desktop": "https://orderfoodonline.deno.dev/public/images/image-macaron-desktop.jpg"
  }'::jsonb),

  (4, 'Classic Tiramisu', 'Tiramisu', 5.5, '{
    "thumbnail": "https://orderfoodonline.deno.dev/public/images/image-tiramisu-thumbnail.jpg",
    "mobile": "https://orderfoodonline.deno.dev/public/images/image-tiramisu-mobile.jpg",
    "tablet": "https://orderfoodonline.deno.dev/public/images/image-tiramisu-tablet.jpg",
    "desktop": "https://orderfoodonline.deno.dev/public/images/image-tiramisu-desktop.jpg"
  }'::jsonb),

  (5, 'Pistachio Baklava', 'Baklava', 4, '{
    "thumbnail": "https://orderfoodonline.deno.dev/public/images/image-baklava-thumbnail.jpg",
    "mobile": "https://orderfoodonline.deno.dev/public/images/image-baklava-mobile.jpg",
    "tablet": "https://orderfoodonline.deno.dev/public/images/image-baklava-tablet.jpg",
    "desktop": "https://orderfoodonline.deno.dev/public/images/image-baklava-desktop.jpg"
  }'::jsonb),

  (6, 'Lemon Meringue Pie', 'Pie', 5, '{
    "thumbnail": "https://orderfoodonline.deno.dev/public/images/image-meringue-thumbnail.jpg",
    "mobile": "https://orderfoodonline.deno.dev/public/images/image-meringue-mobile.jpg",
    "tablet": "https://orderfoodonline.deno.dev/public/images/image-meringue-tablet.jpg",
    "desktop": "https://orderfoodonline.deno.dev/public/images/image-meringue-desktop.jpg"
  }'::jsonb),

  (7, 'Red Velvet Cake', 'Cake', 4.5, '{
    "thumbnail": "https://orderfoodonline.deno.dev/public/images/image-cake-thumbnail.jpg",
    "mobile": "https://orderfoodonline.deno.dev/public/images/image-cake-mobile.jpg",
    "tablet": "https://orderfoodonline.deno.dev/public/images/image-cake-tablet.jpg",
    "desktop": "https://orderfoodonline.deno.dev/public/images/image-cake-desktop.jpg"
  }'::jsonb),

  (8, 'Salted Caramel Brownie', 'Brownie', 4.5, '{
    "thumbnail": "https://orderfoodonline.deno.dev/public/images/image-brownie-thumbnail.jpg",
    "mobile": "https://orderfoodonline.deno.dev/public/images/image-brownie-mobile.jpg",
    "tablet": "https://orderfoodonline.deno.dev/public/images/image-brownie-tablet.jpg",
    "desktop": "https://orderfoodonline.deno.dev/public/images/image-brownie-desktop.jpg"
  }'::jsonb),

  (9, 'Vanilla Panna Cotta', 'Panna Cotta', 6.5, '{
    "thumbnail": "https://orderfoodonline.deno.dev/public/images/image-panna-cotta-thumbnail.jpg",
    "mobile": "https://orderfoodonline.deno.dev/public/images/image-panna-cotta-mobile.jpg",
    "tablet": "https://orderfoodonline.deno.dev/public/images/image-panna-cotta-tablet.jpg",
    "desktop": "https://orderfoodonline.deno.dev/public/images/image-panna-cotta-desktop.jpg"
  }'::jsonb);

-- migrate:down
DELETE FROM products WHERE id BETWEEN 1 AND 9;
