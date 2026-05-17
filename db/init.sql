BEGIN;

DROP TABLE IF EXISTS similar_movies;
DROP TABLE IF EXISTS recommendations;
DROP TABLE IF EXISTS user_interactions;
DROP TABLE IF EXISTS movies;
DROP TABLE IF EXISTS users;

CREATE TABLE users (
    id BIGSERIAL PRIMARY KEY,
    username TEXT NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE movies (
    id BIGSERIAL PRIMARY KEY,
    title TEXT NOT NULL,
    genres TEXT[] NOT NULL DEFAULT '{}'::TEXT[],
    release_year INT NOT NULL CHECK (release_year >= 1888),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE user_interactions (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    movie_id BIGINT NOT NULL REFERENCES movies(id) ON DELETE CASCADE,
    interaction_type TEXT NOT NULL CHECK (interaction_type IN ('view', 'rating', 'favorite')),
    score NUMERIC(3, 2) NOT NULL CHECK (score >= 1 AND score <= 5),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (user_id, movie_id)
);

CREATE TABLE recommendations (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    movie_id BIGINT NOT NULL REFERENCES movies(id) ON DELETE CASCADE,
    score NUMERIC(10, 6) NOT NULL CHECK (score >= 0),
    rank INT NOT NULL CHECK (rank > 0),
    model_version TEXT NOT NULL DEFAULT 'seed',
    generated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (user_id, movie_id, model_version)
);

CREATE TABLE similar_movies (
    id BIGSERIAL PRIMARY KEY,
    movie_id BIGINT NOT NULL REFERENCES movies(id) ON DELETE CASCADE,
    similar_movie_id BIGINT NOT NULL REFERENCES movies(id) ON DELETE CASCADE,
    score NUMERIC(10, 6) NOT NULL CHECK (score >= 0 AND score <= 1),
    rank INT NOT NULL CHECK (rank > 0),
    model_version TEXT NOT NULL DEFAULT 'seed',
    generated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (movie_id <> similar_movie_id),
    UNIQUE (movie_id, similar_movie_id, model_version)
);

CREATE INDEX idx_user_interactions_user_id ON user_interactions(user_id);
CREATE INDEX idx_user_interactions_movie_id ON user_interactions(movie_id);
CREATE INDEX idx_user_interactions_created_at ON user_interactions(created_at);

CREATE INDEX idx_recommendations_user_id ON recommendations(user_id);
CREATE INDEX idx_recommendations_movie_id ON recommendations(movie_id);
CREATE INDEX idx_recommendations_generated_at ON recommendations(generated_at);
CREATE INDEX idx_recommendations_user_rank ON recommendations(user_id, rank);

CREATE INDEX idx_similar_movies_movie_id ON similar_movies(movie_id);
CREATE INDEX idx_similar_movies_similar_movie_id ON similar_movies(similar_movie_id);
CREATE INDEX idx_similar_movies_generated_at ON similar_movies(generated_at);
CREATE INDEX idx_similar_movies_movie_rank ON similar_movies(movie_id, rank);

INSERT INTO users (id, username, created_at) VALUES
    (1, 'user_sci_fi_action', now()),
    (2, 'user_sci_fi_fantasy', now()),
    (3, 'user_romance_drama', now()),
    (4, 'user_horror_thriller', now()),
    (5, 'user_adventure_family', now());

INSERT INTO movies (id, title, genres, release_year, created_at) VALUES
    (1, 'The Space Odyssey', ARRAY['Sci-Fi', 'Adventure'], 2018, now()),
    (2, 'Galactic Frontier', ARRAY['Sci-Fi', 'Action'], 2020, now()),
    (3, 'Robot Dawn', ARRAY['Sci-Fi', 'Drama'], 2019, now()),
    (4, 'Time Loop', ARRAY['Sci-Fi', 'Thriller'], 2021, now()),
    (5, 'Alien Signal', ARRAY['Sci-Fi', 'Mystery'], 2022, now()),
    (6, 'Love in Paris', ARRAY['Romance', 'Drama'], 2017, now()),
    (7, 'Summer Letters', ARRAY['Romance'], 2016, now()),
    (8, 'Midnight Cafe', ARRAY['Romance', 'Drama'], 2019, now()),
    (9, 'Wedding Promise', ARRAY['Romance', 'Comedy'], 2020, now()),
    (10, 'Rainy Hearts', ARRAY['Romance', 'Drama'], 2021, now()),
    (11, 'Haunted Manor', ARRAY['Horror'], 2015, now()),
    (12, 'Silent Forest', ARRAY['Horror', 'Mystery'], 2018, now()),
    (13, 'Night Visitor', ARRAY['Horror', 'Thriller'], 2020, now()),
    (14, 'Dark Basement', ARRAY['Horror'], 2021, now()),
    (15, 'Lake of Shadows', ARRAY['Horror', 'Mystery'], 2022, now()),
    (16, 'Detective North', ARRAY['Crime', 'Thriller'], 2017, now()),
    (17, 'Hidden Witness', ARRAY['Crime', 'Drama'], 2019, now()),
    (18, 'City Chase', ARRAY['Action', 'Thriller'], 2020, now()),
    (19, 'Final Evidence', ARRAY['Crime', 'Drama'], 2021, now()),
    (20, 'Code Red', ARRAY['Action'], 2022, now()),
    (21, 'Dragon Kingdom', ARRAY['Fantasy', 'Adventure'], 2018, now()),
    (22, 'Magic Academy', ARRAY['Fantasy', 'Family'], 2019, now()),
    (23, 'Lost Treasure', ARRAY['Adventure'], 2017, now()),
    (24, 'Ocean Quest', ARRAY['Adventure', 'Family'], 2020, now()),
    (25, 'Laugh Out Loud', ARRAY['Comedy'], 2021, now());

INSERT INTO user_interactions (user_id, movie_id, interaction_type, score, created_at) VALUES
    (1, 1, 'favorite', 5.00, now() - INTERVAL '80 days'),
    (1, 2, 'rating', 5.00, now() - INTERVAL '79 days'),
    (1, 3, 'view', 4.00, now() - INTERVAL '78 days'),
    (1, 4, 'rating', 4.00, now() - INTERVAL '77 days'),
    (1, 5, 'view', 4.00, now() - INTERVAL '76 days'),
    (1, 16, 'rating', 4.00, now() - INTERVAL '75 days'),
    (1, 17, 'view', 4.00, now() - INTERVAL '74 days'),
    (1, 18, 'favorite', 5.00, now() - INTERVAL '73 days'),
    (1, 19, 'rating', 4.00, now() - INTERVAL '72 days'),
    (1, 20, 'rating', 5.00, now() - INTERVAL '71 days'),
    (1, 21, 'view', 3.00, now() - INTERVAL '70 days'),
    (1, 23, 'view', 3.00, now() - INTERVAL '69 days'),
    (1, 24, 'view', 3.00, now() - INTERVAL '68 days'),
    (1, 25, 'view', 2.00, now() - INTERVAL '67 days'),
    (1, 6, 'view', 2.00, now() - INTERVAL '66 days'),
    (1, 11, 'view', 1.00, now() - INTERVAL '65 days'),

    (2, 1, 'rating', 5.00, now() - INTERVAL '64 days'),
    (2, 2, 'favorite', 5.00, now() - INTERVAL '63 days'),
    (2, 3, 'rating', 4.00, now() - INTERVAL '62 days'),
    (2, 4, 'view', 4.00, now() - INTERVAL '61 days'),
    (2, 5, 'rating', 5.00, now() - INTERVAL '60 days'),
    (2, 16, 'view', 3.00, now() - INTERVAL '59 days'),
    (2, 18, 'view', 3.00, now() - INTERVAL '58 days'),
    (2, 20, 'view', 3.00, now() - INTERVAL '57 days'),
    (2, 21, 'favorite', 5.00, now() - INTERVAL '56 days'),
    (2, 22, 'rating', 5.00, now() - INTERVAL '55 days'),
    (2, 23, 'rating', 4.00, now() - INTERVAL '54 days'),
    (2, 24, 'view', 4.00, now() - INTERVAL '53 days'),
    (2, 25, 'view', 3.00, now() - INTERVAL '52 days'),
    (2, 7, 'view', 2.00, now() - INTERVAL '51 days'),
    (2, 8, 'view', 2.00, now() - INTERVAL '50 days'),
    (2, 12, 'view', 1.00, now() - INTERVAL '49 days'),

    (3, 6, 'favorite', 5.00, now() - INTERVAL '48 days'),
    (3, 7, 'rating', 5.00, now() - INTERVAL '47 days'),
    (3, 8, 'rating', 5.00, now() - INTERVAL '46 days'),
    (3, 9, 'favorite', 4.50, now() - INTERVAL '45 days'),
    (3, 10, 'rating', 4.00, now() - INTERVAL '44 days'),
    (3, 17, 'view', 2.00, now() - INTERVAL '43 days'),
    (3, 19, 'view', 3.00, now() - INTERVAL '42 days'),
    (3, 21, 'view', 2.00, now() - INTERVAL '41 days'),
    (3, 22, 'view', 2.00, now() - INTERVAL '40 days'),
    (3, 23, 'view', 3.00, now() - INTERVAL '39 days'),
    (3, 24, 'view', 4.00, now() - INTERVAL '38 days'),
    (3, 25, 'rating', 5.00, now() - INTERVAL '37 days'),
    (3, 1, 'view', 1.00, now() - INTERVAL '36 days'),
    (3, 2, 'view', 1.00, now() - INTERVAL '35 days'),
    (3, 11, 'view', 1.00, now() - INTERVAL '34 days'),
    (3, 13, 'view', 1.00, now() - INTERVAL '33 days'),

    (4, 11, 'favorite', 5.00, now() - INTERVAL '32 days'),
    (4, 12, 'rating', 5.00, now() - INTERVAL '31 days'),
    (4, 13, 'rating', 4.50, now() - INTERVAL '30 days'),
    (4, 14, 'favorite', 4.00, now() - INTERVAL '29 days'),
    (4, 15, 'rating', 5.00, now() - INTERVAL '28 days'),
    (4, 16, 'rating', 4.00, now() - INTERVAL '27 days'),
    (4, 17, 'favorite', 5.00, now() - INTERVAL '26 days'),
    (4, 18, 'rating', 4.00, now() - INTERVAL '25 days'),
    (4, 19, 'rating', 4.00, now() - INTERVAL '24 days'),
    (4, 20, 'view', 3.00, now() - INTERVAL '23 days'),
    (4, 25, 'view', 2.00, now() - INTERVAL '22 days'),
    (4, 5, 'view', 2.00, now() - INTERVAL '21 days'),
    (4, 4, 'view', 2.00, now() - INTERVAL '20 days'),
    (4, 1, 'view', 1.00, now() - INTERVAL '19 days'),
    (4, 6, 'view', 1.00, now() - INTERVAL '18 days'),
    (4, 8, 'view', 2.00, now() - INTERVAL '17 days'),

    (5, 21, 'rating', 5.00, now() - INTERVAL '16 days'),
    (5, 22, 'favorite', 5.00, now() - INTERVAL '15 days'),
    (5, 23, 'favorite', 5.00, now() - INTERVAL '14 days'),
    (5, 24, 'rating', 5.00, now() - INTERVAL '13 days'),
    (5, 25, 'view', 4.00, now() - INTERVAL '12 days'),
    (5, 6, 'rating', 4.00, now() - INTERVAL '11 days'),
    (5, 7, 'view', 3.00, now() - INTERVAL '10 days'),
    (5, 8, 'view', 4.00, now() - INTERVAL '9 days'),
    (5, 9, 'view', 3.00, now() - INTERVAL '8 days'),
    (5, 10, 'view', 3.00, now() - INTERVAL '7 days'),
    (5, 18, 'view', 4.00, now() - INTERVAL '6 days'),
    (5, 20, 'view', 4.00, now() - INTERVAL '5 days'),
    (5, 2, 'view', 3.00, now() - INTERVAL '4 days'),
    (5, 3, 'view', 3.00, now() - INTERVAL '3 days'),
    (5, 12, 'view', 2.00, now() - INTERVAL '2 days'),
    (5, 15, 'view', 2.00, now() - INTERVAL '1 day');

SELECT setval('users_id_seq', (SELECT MAX(id) FROM users));
SELECT setval('movies_id_seq', (SELECT MAX(id) FROM movies));
SELECT setval('user_interactions_id_seq', (SELECT MAX(id) FROM user_interactions));

COMMIT;
