CREATE TABLE company_liable_people (
    id BIGINT PRIMARY KEY,
    company_information_id BIGINT NOT NULL,
    name VARCHAR(191) NOT NULL,
    position VARCHAR(191),
    email_address VARCHAR(191),
    phone_number VARCHAR(50),
    created_at TIMESTAMP NULL,
    updated_at TIMESTAMP NULL,
    CONSTRAINT fk_company_liable_person_company_information FOREIGN KEY (company_information_id) REFERENCES company_informations(id) ON DELETE CASCADE
);