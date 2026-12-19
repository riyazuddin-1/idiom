INSERT INTO organizations (id, name, slug, status)
VALUES ('org_1d10m', 'Idiom', 'idiom', 'active')
ON CONFLICT (id) DO NOTHING;

INSERT INTO projects (
    id,
    organization_id,
    name,
    slug,
    description,
    status,
    auth_options,
    redirect_urls,
    allowed_origins
)
VALUES (
    'idiom',
    'org_1d10m',
    'Idiom Console',
    'idiom',
    'Idiom Console authentication project',
    'active',
    ARRAY['email']::text[],
    '[{"device":"web","url":"http://localhost:5173/callback"},{"device":"web","url":"http://localhost:8081/callback"}]'::jsonb,
    ARRAY['http://localhost:5173', 'http://localhost:8081']::text[]
)
ON CONFLICT (id) DO NOTHING;
