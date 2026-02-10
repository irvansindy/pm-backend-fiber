CREATE TABLE model_has_roles (
    role_id BIGINT UNSIGNED NOT NULL,
    model_id BIGINT UNSIGNED NOT NULL,
    model_type VARCHAR(100) NOT NULL,
    PRIMARY KEY (role_id, model_id, model_type)
);