import logging
import os
from dataclasses import dataclass

import pandas as pd
import psycopg2
from sqlalchemy import URL, create_engine


logger = logging.getLogger(__name__)


@dataclass(frozen=True)
class DatabaseConfig:
    host: str
    port: int
    name: str
    user: str
    password: str


def load_database_config() -> DatabaseConfig:
    return DatabaseConfig(
        host=os.getenv("DB_HOST", "localhost"),
        port=int(os.getenv("DB_PORT", "5432")),
        name=os.getenv("DB_NAME", "recommendation_db"),
        user=os.getenv("DB_USER", "admin"),
        password=os.getenv("DB_PASSWORD", "admin"),
    )


def get_connection(config: DatabaseConfig | None = None):
    config = config or load_database_config()
    return psycopg2.connect(
        host=config.host,
        port=config.port,
        dbname=config.name,
        user=config.user,
        password=config.password,
    )


def get_engine(config: DatabaseConfig | None = None):
    config = config or load_database_config()
    url = URL.create(
        drivername="postgresql+psycopg2",
        username=config.user,
        password=config.password,
        host=config.host,
        port=config.port,
        database=config.name,
    )
    return create_engine(url)


def load_users(connection) -> pd.DataFrame:
    logger.info("Loading users from PostgreSQL")
    return pd.read_sql_query(
        "SELECT id, username, created_at FROM users ORDER BY id",
        connection,
    )


def load_movies(connection) -> pd.DataFrame:
    logger.info("Loading movies from PostgreSQL")
    return pd.read_sql_query(
        "SELECT id, title, genres, release_year, created_at FROM movies ORDER BY id",
        connection,
    )


def load_interactions(connection) -> pd.DataFrame:
    logger.info("Loading user interactions from PostgreSQL")
    return pd.read_sql_query(
        """
        SELECT
            id,
            user_id,
            movie_id,
            interaction_type,
            score::float8 AS score,
            created_at
        FROM user_interactions
        ORDER BY user_id, movie_id, created_at
        """,
        connection,
    )


def load_all(connection) -> tuple[pd.DataFrame, pd.DataFrame, pd.DataFrame]:
    users = load_users(connection)
    movies = load_movies(connection)
    interactions = load_interactions(connection)

    logger.info(
        "Loaded data: users=%d, movies=%d, interactions=%d",
        len(users),
        len(movies),
        len(interactions),
    )
    return users, movies, interactions
