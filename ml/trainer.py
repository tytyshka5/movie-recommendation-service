import logging
import os
from datetime import UTC, datetime

import pandas as pd
from psycopg2.extras import execute_values

from data_loader import get_connection, get_engine, load_all
from evaluator import evaluate
from preprocessing import build_user_item_matrix, clean_interactions
from recommender import generate_recommendations, generate_similar_movies
from similarity import calculate_item_similarity


logger = logging.getLogger(__name__)


def train() -> dict:
    top_n = int(os.getenv("MODEL_TOP_N", "20"))
    similar_top_k = int(os.getenv("SIMILAR_TOP_K", "20"))
    model_version = _model_version()

    logger.info(
        "Starting training pipeline: model_version=%s, top_n=%d, similar_top_k=%d",
        model_version,
        top_n,
        similar_top_k,
    )

    engine = get_engine()
    users, movies, interactions = load_all(engine)

    cleaned_interactions = clean_interactions(interactions)
    user_item_matrix = build_user_item_matrix(cleaned_interactions)
    similarity_matrix = calculate_item_similarity(user_item_matrix)
    recommendations = generate_recommendations(user_item_matrix, similarity_matrix, top_n)
    similar_movies = generate_similar_movies(similarity_matrix, similar_top_k)

    metrics = evaluate(recommendations, cleaned_interactions, k=min(top_n, 10))

    with get_connection() as connection:
        save_results(connection, recommendations, similar_movies, model_version)

    result = {
        "model_version": model_version,
        "users": int(len(users)),
        "movies": int(len(movies)),
        "interactions": int(len(interactions)),
        "recommendations": int(len(recommendations)),
        "similar_movies": int(len(similar_movies)),
        "metrics": metrics,
    }
    logger.info("Training pipeline finished: %s", result)
    return result


def save_results(
    connection,
    recommendations: pd.DataFrame,
    similar_movies: pd.DataFrame,
    model_version: str,
) -> None:
    logger.info("Saving recommendations and similar movies to PostgreSQL")

    with connection.cursor() as cursor:
        cursor.execute("DELETE FROM recommendations")
        cursor.execute("DELETE FROM similar_movies")

        if not recommendations.empty:
            recommendation_rows = [
                (
                    int(row.user_id),
                    int(row.movie_id),
                    float(row.score),
                    int(row.rank),
                    model_version,
                )
                for row in recommendations.itertuples(index=False)
            ]
            execute_values(
                cursor,
                """
                INSERT INTO recommendations (
                    user_id,
                    movie_id,
                    score,
                    rank,
                    model_version,
                    generated_at
                )
                VALUES %s
                ON CONFLICT (user_id, movie_id, model_version)
                DO UPDATE SET
                    score = EXCLUDED.score,
                    rank = EXCLUDED.rank,
                    generated_at = EXCLUDED.generated_at
                """,
                recommendation_rows,
                template="(%s, %s, %s, %s, %s, now())",
            )

        if not similar_movies.empty:
            similar_rows = [
                (
                    int(row.movie_id),
                    int(row.similar_movie_id),
                    float(row.score),
                    int(row.rank),
                    model_version,
                )
                for row in similar_movies.itertuples(index=False)
            ]
            execute_values(
                cursor,
                """
                INSERT INTO similar_movies (
                    movie_id,
                    similar_movie_id,
                    score,
                    rank,
                    model_version,
                    generated_at
                )
                VALUES %s
                ON CONFLICT (movie_id, similar_movie_id, model_version)
                DO UPDATE SET
                    score = EXCLUDED.score,
                    rank = EXCLUDED.rank,
                    generated_at = EXCLUDED.generated_at
                """,
                similar_rows,
                template="(%s, %s, %s, %s, %s, now())",
            )

    connection.commit()
    logger.info(
        "Saved rows: recommendations=%d, similar_movies=%d",
        len(recommendations),
        len(similar_movies),
    )


def _model_version() -> str:
    return datetime.now(UTC).strftime("item_cf_%Y%m%d%H%M%S")
