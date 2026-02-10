CREATE TABLE company_addresses (
    id BIGINT PRIMARY KEY,
    company_information_id BIGINT NOT NULL,

    address TEXT,
    country VARCHAR(191),
    state_province INT(10),
    city INT(10),
    postal_code VARCHAR(20),
    phone_number VARCHAR(50),
    fax_number VARCHAR(50),
    latitude DOUBLE(15,8),
    longitude DOUBLE(15,8),

    created_at TIMESTAMP NULL,
    updated_at TIMESTAMP NULL,

    CONSTRAINT fk_company_address_company_information
        FOREIGN KEY (company_information_id)
        REFERENCES company_informations(id)
        ON DELETE CASCADE,

);