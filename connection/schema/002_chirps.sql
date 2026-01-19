-- +goose up
CREATE TABLE chirps (
id UUID PRIMARY KEY, 
	created_at timestamp,
	updated_at timestamp,
	body TEXT NOT NULL,
	user_id UUID NOT NULL,
	CONSTRAINT fk_users FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

-- +goose down
DROP TABLE chirps;
