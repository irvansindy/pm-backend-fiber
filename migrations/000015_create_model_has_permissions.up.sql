CREATE TABLE model_has_permissions (
    permission_id BIGINT UNSIGNED NOT NULL,
    model_id BIGINT UNSIGNED NOT NULL,
    model_type VARCHAR(100) NOT NULL,
    PRIMARY KEY (permission_id, model_id, model_type)
);