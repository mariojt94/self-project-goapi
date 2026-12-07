-- self_project.products definition

-- Drop table

-- DROP TABLE self_project.products;

CREATE TABLE self_project.products (
	id varchar(50) NOT NULL,
	product_name varchar(100) NULL,
	product_type varchar(20) NULL,
	created_date timestamp NULL,
	modified_date timestamp NULL,
	CONSTRAINT products_id_not_null NOT NULL id,
	CONSTRAINT products_pk PRIMARY KEY (id)
);