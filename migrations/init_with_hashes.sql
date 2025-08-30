CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    username VARCHAR(50) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    role VARCHAR(10) NOT NULL CHECK (role IN ('admin', 'worker')),
    capacity INT DEFAULT 3 CHECK (capacity > 0),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP
);

CREATE TABLE IF NOT EXISTS tasks (
    id SERIAL PRIMARY KEY,
    priority INT NOT NULL CHECK (priority > 0),
    status VARCHAR(20) NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'in_progress', 'completed', 'validated')),
    assigned_to INT REFERENCES users(id),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    result TEXT
);

-- Sample data with placeholder passwords (to be replaced dynamically)
INSERT INTO users (username, password_hash, role, capacity) VALUES
('admin', '$2a$10$gM1/kqzO1pwu/cFI7r/lIeiFgjRSQfh8V0GkR/UA8hyNp4AHB.zUG', 'admin', 999),
('worker', '$2a$10$FYzEFPjWKTzr/x9mVl0QEuDtalhF1b9qMIR.tRO0cqZSiBhxS.dw6', 'worker', 3);