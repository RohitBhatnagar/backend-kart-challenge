-- migrate:up
CREATE TABLE IF NOT EXISTS products (
  id SERIAL PRIMARY KEY,
  name text NOT NULL,
  price numeric NOT NULL,
  category text,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  image jsonb NOT NULL CHECK (
    image ?& ARRAY['thumbnail','mobile','tablet','desktop']
    AND jsonb_typeof(image->'thumbnail') = 'string'
    AND jsonb_typeof(image->'mobile')    = 'string'
    AND jsonb_typeof(image->'tablet')    = 'string'
    AND jsonb_typeof(image->'desktop')   = 'string'
  )
);

-- migrate:down
DROP TABLE IF EXISTS products;