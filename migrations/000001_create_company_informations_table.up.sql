CREATE TABLE company_informations (
    id BIGINT PRIMARY KEY,
    form_link_id BIGINT,
    user_id INTEGER NOT NULL,
    name VARCHAR(191),
    group_name VARCHAR(191),
    type VARCHAR(20) NOT NULL,
    established_year VARCHAR(191),
    total_employee INTEGER,
    owner_name VARCHAR(191),
    npwp VARCHAR(191),
    business_classification VARCHAR(191),
    business_classification_detail TEXT,
    other_business VARCHAR(191),
    website_address VARCHAR(191),
    system_management VARCHAR(191),
    contact_person VARCHAR(191),
    communication_language VARCHAR(191),
    email_address VARCHAR(191),
    term_of_payment VARCHAR(255),
    credit_limit INTEGER,
    supplier_number VARCHAR(191),
    status VARCHAR(20) NOT NULL,
    offcie_id INTEGER UNSIGNED,
    department_id INTEGER UNSIGNED,
    blacklist BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMP NULL,
    updated_at TIMESTAMP NULL,
    CONSTRAINT fk_company_information_form_link FOREIGN KEY (form_link_id) REFERENCES form_links(id) ON DELETE
    SET
        NULL,
        CONSTRAINT chk_company_information_type CHECK (type IN ('vendor', 'customer')),
        CONSTRAINT chk_company_information_status CHECK (
            status IN ('checking', 'checking 2', 'approved', 'reject')
        )
);