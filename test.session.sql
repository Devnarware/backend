-- @block

CREATE TABLE USERS(
    id INT PRIMARY KEY AUTO_INCREMENT,
    email VARCHAR(255) UNIQUE,
    bio TEXT,
    country VARCHAR(2)
);

-- @block

INSERT INTO Users(email, bio, country)
VALUES(
    'example@mail.com',
    'cooking something',
    'IN'
)

-- @block

INSERT INTO Users(email, bio, country)

VALUES ( 'dev@mail.com','cooking','IN'),
       ('ved@mail.com','eating','IN'),
       ('khed@mail.com','sleeping','IN'),
       ('shade@mail.com','nothing','JP');

-- @block

SELECT * FROM Users;