CREATE TABLE company_attachments (
    id SERIAL PRIMARY KEY,
    company_information_id INT NOT NULL,
    file_name VARCHAR(255) NOT NULL,
    file_path VARCHAR(255) NOT NULL,
    file_size INT(11) NOT NULL,
    file_type VARCHAR(10) NOT NULL,
    sort_order INT(11) NOT NULL DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (company_information_id) REFERENCES company_informations(id) ON DELETE CASCADE
);