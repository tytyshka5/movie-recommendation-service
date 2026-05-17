import logging

import pandas as pd


logger = logging.getLogger(__name__)


def generate_recommendations(
    user_item_matrix: pd.DataFrame,
    similarity_matrix: pd.DataFrame,
    top_n: int = 20,
) -> pd.DataFrame:
    logger.info("Generating Top-%d recommendations for users", top_n)

    if user_item_matrix.empty or similarity_matrix.empty:
        logger.warning("No recommendations generated because input matrices are empty")
        return _empty_recommendations()

    rows: list[dict] = []
    all_movie_ids = list(user_item_matrix.columns)

    for user_id, user_scores in user_item_matrix.iterrows():
        watched_movie_ids = set(user_scores[user_scores > 0].index)
        candidate_scores: list[tuple[int, float]] = []

        for movie_id in all_movie_ids:
            if movie_id in watched_movie_ids:
                continue

            if movie_id not in similarity_matrix.index:
                continue

            score = _score_candidate(movie_id, user_scores, watched_movie_ids, similarity_matrix)
            if score > 0:
                candidate_scores.append((int(movie_id), float(score)))

        candidate_scores.sort(key=lambda item: (-item[1], item[0]))

        for rank, (movie_id, score) in enumerate(candidate_scores[:top_n], start=1):
            rows.append(
                {
                    "user_id": int(user_id),
                    "movie_id": movie_id,
                    "score": score,
                    "rank": rank,
                }
            )

    recommendations = pd.DataFrame(rows, columns=["user_id", "movie_id", "score", "rank"])
    logger.info("Generated recommendations rows=%d", len(recommendations))
    return recommendations


def generate_similar_movies(
    similarity_matrix: pd.DataFrame,
    top_k: int = 20,
) -> pd.DataFrame:
    logger.info("Generating Top-%d similar movies", top_k)

    if similarity_matrix.empty:
        logger.warning("No similar movies generated because similarity matrix is empty")
        return _empty_similar_movies()

    rows: list[dict] = []
    for movie_id in similarity_matrix.index:
        similar_scores = similarity_matrix.loc[movie_id].drop(labels=[movie_id], errors="ignore")
        similar_scores = similar_scores[similar_scores > 0].sort_values(ascending=False)

        for rank, (similar_movie_id, score) in enumerate(similar_scores.head(top_k).items(), start=1):
            rows.append(
                {
                    "movie_id": int(movie_id),
                    "similar_movie_id": int(similar_movie_id),
                    "score": float(score),
                    "rank": rank,
                }
            )

    similar_movies = pd.DataFrame(
        rows,
        columns=["movie_id", "similar_movie_id", "score", "rank"],
    )
    logger.info("Generated similar movie rows=%d", len(similar_movies))
    return similar_movies


def _score_candidate(
    movie_id: int,
    user_scores: pd.Series,
    watched_movie_ids: set[int],
    similarity_matrix: pd.DataFrame,
) -> float:
    numerator = 0.0
    denominator = 0.0

    for watched_movie_id in watched_movie_ids:
        if watched_movie_id not in similarity_matrix.columns:
            continue

        similarity = float(similarity_matrix.at[movie_id, watched_movie_id])
        if similarity <= 0:
            continue

        interaction_score = float(user_scores[watched_movie_id])
        numerator += similarity * interaction_score
        denominator += abs(similarity)

    if denominator == 0:
        return 0.0

    return numerator / denominator


def _empty_recommendations() -> pd.DataFrame:
    return pd.DataFrame(columns=["user_id", "movie_id", "score", "rank"])


def _empty_similar_movies() -> pd.DataFrame:
    return pd.DataFrame(columns=["movie_id", "similar_movie_id", "score", "rank"])
