-- site_managers: maps users who have site manager role to specific sites
CREATE TABLE site_managers (
    user_id UUID NOT NULL,
    site_id UUID NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    PRIMARY KEY (user_id, site_id),
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    FOREIGN KEY (site_id) REFERENCES sites(id) ON DELETE CASCADE
);

CREATE INDEX idx_site_managers_user_id ON site_managers(user_id);
CREATE INDEX idx_site_managers_site_id ON site_managers(site_id);
