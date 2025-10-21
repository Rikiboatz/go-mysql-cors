CREATE TABLE users (
    id SERIAL NOT NULL,
    name VARCHAR(255) NOT NULL,
    email VARCHAR(255) NOT NULL UNIQUE,
    created_at TIMESTAMP DEFAULT NOW(),
    PRIMARY KEY (id)
);



INSERT INTO users(name, email, created_at) VALUES('boatz', 'boatz@gmail.com', CURRENT_TIMESTAMP);

SELECT * FROM users;