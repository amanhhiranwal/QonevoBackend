-- City replaces the website URL on the contact form.
-- website_url is intentionally kept so existing records (and any
-- integration still sending "websiteUrl") remain valid.
ALTER TABLE contacts
    ADD COLUMN IF NOT EXISTS city VARCHAR(100);
