ALTER TABLE app.profile
    DROP COLUMN IF EXISTS tech_stack,
    DROP COLUMN IF EXISTS architecture_summary;