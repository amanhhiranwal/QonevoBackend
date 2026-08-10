-- 1. Deduplicate existing rows keeping the latest row per (product_id, category, spec_key)
DELETE FROM product_specifications a USING product_specifications b
WHERE a.id < b.id
  AND a.product_id = b.product_id
  AND a.category = b.category
  AND a.spec_key = b.spec_key;

-- 2. Add unique constraint on (product_id, category, spec_key)
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint WHERE conname = 'uq_product_specifications_prod_cat_key'
    ) THEN
        ALTER TABLE product_specifications
        ADD CONSTRAINT uq_product_specifications_prod_cat_key
        UNIQUE (product_id, category, spec_key);
    END IF;
END $$;
