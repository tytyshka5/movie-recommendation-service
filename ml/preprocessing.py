import logging

import pandas as pd


logger = logging.getLogger(__name__)

REQUIRED_INTERACTION_COLUMNS = ["user_id", "movie_id", "score"]


def clean_interactions(interactions: pd.DataFrame) -> pd.DataFrame:
    logger.info("Preprocessing interactions")

    if interactions.empty:
        logger.warning("Interactions dataframe is empty")
        return pd.DataFrame(columns=REQUIRED_INTERACTION_COLUMNS)

    missing_columns = [
        column for column in REQUIRED_INTERACTION_COLUMNS if column not in interactions.columns
    ]
    if missing_columns:
        raise ValueError(f"Missing interaction columns: {missing_columns}")

    cleaned = interactions.copy()
    cleaned = cleaned.dropna(subset=["user_id", "movie_id", "score"])
    cleaned["user_id"] = cleaned["user_id"].astype(int)
    cleaned["movie_id"] = cleaned["movie_id"].astype(int)
    cleaned["score"] = pd.to_numeric(cleaned["score"], errors="coerce")
    cleaned = cleaned.dropna(subset=["score"])
    cleaned = cleaned[(cleaned["score"] >= 1.0) & (cleaned["score"] <= 5.0)]

    before_dedup = len(cleaned)
    cleaned = (
        cleaned.sort_values(["user_id", "movie_id", "score"])
        .groupby(["user_id", "movie_id"], as_index=False)
        .agg({"score": "max"})
    )
    logger.info(
        "Cleaned interactions: before_dedup=%d, after_dedup=%d",
        before_dedup,
        len(cleaned),
    )

    return cleaned


def build_user_item_matrix(interactions: pd.DataFrame) -> pd.DataFrame:
    logger.info("Building user-item matrix")
    cleaned = clean_interactions(interactions)

    if cleaned.empty:
        return pd.DataFrame(dtype=float)

    matrix = cleaned.pivot_table(
        index="user_id",
        columns="movie_id",
        values="score",
        aggfunc="max",
        fill_value=0.0,
    )
    matrix = matrix.sort_index(axis=0).sort_index(axis=1)

    logger.info("User-item matrix shape: users=%d, movies=%d", *matrix.shape)
    return matrix.astype(float)
