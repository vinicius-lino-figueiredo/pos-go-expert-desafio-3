CREATE TABLE orders (
	id          VARCHAR(36) NOT NULL PRIMARY KEY,
	price       REAL NOT NULL,
	tax         REAL NOT NULL,
	final_price REAL NOT NULL
);
