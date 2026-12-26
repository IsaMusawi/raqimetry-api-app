CREATE SCHEMA IF NOT EXISTS app;

-- Blog Categories & Tags
CREATE TABLE IF NOT EXISTS app.categories (
    id UUID PRIMARY KEY,
    name VARCHAR(100) NOT NULL UNIQUE,
    slug VARCHAR(120) NOT NULL UNIQUE,
    description TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS app.tags (
    id UUID PRIMARY KEY,
    name VARCHAR(100) NOT NULL UNIQUE,
    slug VARCHAR(120) NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Blog Posts
CREATE TABLE IF NOT EXISTS app.posts (
    id UUID PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    slug VARCHAR(255) NOT NULL UNIQUE,
    excerpt TEXT NOT NULL DEFAULT '',
    content TEXT NOT NULL DEFAULT '',
    cover_media_id UUID NULL,
    category_id UUID NULL REFERENCES app.categories(id) ON DELETE SET NULL,
    author_id UUID NULL,
    status VARCHAR(30) NOT NULL DEFAULT 'draft', -- draft | published
    published_at TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS app.post_tags (
    post_id UUID NOT NULL REFERENCES app.posts(id) ON DELETE CASCADE,
    tag_id UUID NOT NULL REFERENCES app.tags(id) ON DELETE CASCADE,
    PRIMARY KEY (post_id, tag_id)
);

-- Portfolio Projects
CREATE TABLE IF NOT EXISTS app.portfolios (
    id UUID PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    slug VARCHAR(255) NOT NULL UNIQUE,
    role VARCHAR(150) NOT NULL DEFAULT '',
    project_type VARCHAR(100) NOT NULL DEFAULT 'enterprise', -- enterprise | personal_mvp | desktop_tool
    tech_stack TEXT[] NOT NULL DEFAULT '{}',
    repo_url VARCHAR(500) NOT NULL DEFAULT '',
    summary TEXT NOT NULL DEFAULT '',
    cover_media_id UUID NULL,
    pdf_media_id UUID NULL,
    sort_order INT NOT NULL DEFAULT 0,
    is_published BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS app.portfolio_sections (
    id UUID PRIMARY KEY,
    portfolio_id UUID NOT NULL REFERENCES app.portfolios(id) ON DELETE CASCADE,
    heading VARCHAR(255) NOT NULL,
    body TEXT NOT NULL,
    sort_order INT NOT NULL DEFAULT 0
);

-- Profile / CV Summary (single row)
CREATE TABLE IF NOT EXISTS app.profile (
    id UUID PRIMARY KEY,
    full_name VARCHAR(255) NOT NULL,
    headline VARCHAR(255) NOT NULL,
    location VARCHAR(150) NOT NULL,
    email VARCHAR(255) NOT NULL,
    phone VARCHAR(50) NOT NULL,
    linkedin_url VARCHAR(500) NOT NULL,
    summary TEXT NOT NULL,
    cv_pdf_media_id UUID NULL,
    portfolio_pdf_media_id UUID NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_app_posts_status_pub ON app.posts (status, published_at DESC);
CREATE INDEX IF NOT EXISTS idx_app_posts_category ON app.posts (category_id);
CREATE INDEX IF NOT EXISTS idx_app_portfolios_order ON app.portfolios (sort_order ASC, created_at DESC);