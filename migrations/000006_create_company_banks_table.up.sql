CREATE TABLE company_banks (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    company_information_id BIGINT NOT NULL,
    bank_name VARCHAR(255) NOT NULL,
    branch VARCHAR(255) NOT NULL,
    account_name VARCHAR(255) NOT NULL,
    account_number VARCHAR(255) NOT NULL,
    city_or_country VARCHAR(255) NOT NULL,
    currency VARCHAR(100) NOT NULL,
    swift_code VARCHAR(100) NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (company_information_id) REFERENCES company_informations(id) ON DELETE CASCADE
);