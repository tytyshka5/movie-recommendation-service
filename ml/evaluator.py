import logging

import pandas as pd


logger = logging.getLogger(__name__)


def precision_at_k(
    recommendations: pd.DataFrame,
    actual_interactions: pd.DataFrame,
    k: int = 10,
) -> float:
    values = _per_user_metrics(recommendations, actual_interactions, k)
    if not values:
        return 0.0
    return float(sum(value["precision"] for value in values) / len(values))


def recall_at_k(
    recommendations: pd.DataFrame,
    actual_interactions: pd.DataFrame,
    k: int = 10,
) -> float:
    values = _per_user_metrics(recommendations, actual_interactions, k)
    if not values:
        return 0.0
    return float(sum(value["recall"] for value in values) / len(values))


def hit_rate(
    recommendations: pd.DataFrame,
    actual_interactions: pd.DataFrame,
    k: int = 10,
) -> float:
    values = _per_user_metrics(recommendations, actual_interactions, k)
    if not values:
        return 0.0
    return float(sum(value["hit"] for value in values) / len(values))


def evaluate(
    recommendations: pd.DataFrame,
    actual_interactions: pd.DataFrame,
    k: int = 10,
) -> dict[str, float]:
    logger.info("Evaluating recommendations at k=%d", k)
    metrics = {
        f"precision@{k}": precision_at_k(recommendations, actual_interactions, k),
        f"recall@{k}": recall_at_k(recommendations, actual_interactions, k),
        "hit_rate": hit_rate(recommendations, actual_interactions, k),
    }
    logger.info("Evaluation metrics: %s", metrics)
    return metrics


def _per_user_metrics(
    recommendations: pd.DataFrame,
    actual_interactions: pd.DataFrame,
    k: int,
) -> list[dict[str, float]]:
    if k <= 0 or recommendations.empty or actual_interactions.empty:
        return []

    required_rec_columns = {"user_id", "movie_id"}
    required_actual_columns = {"user_id", "movie_id"}
    if not required_rec_columns.issubset(recommendations.columns):
        return []
    if not required_actual_columns.issubset(actual_interactions.columns):
        return []

    actual_by_user = (
        actual_interactions.dropna(subset=["user_id", "movie_id"])
        .groupby("user_id")["movie_id"]
        .apply(lambda values: set(values.astype(int)))
        .to_dict()
    )
    if not actual_by_user:
        return []

    recommendations_sorted = recommendations.copy()
    if "rank" in recommendations_sorted.columns:
        recommendations_sorted = recommendations_sorted.sort_values(["user_id", "rank"])
    else:
        recommendations_sorted = recommendations_sorted.sort_values(["user_id", "movie_id"])

    metrics: list[dict[str, float]] = []
    for user_id, actual_items in actual_by_user.items():
        user_recs = recommendations_sorted[recommendations_sorted["user_id"] == user_id].head(k)
        if user_recs.empty or not actual_items:
            metrics.append({"precision": 0.0, "recall": 0.0, "hit": 0.0})
            continue

        recommended_items = set(user_recs["movie_id"].astype(int))
        hits = len(recommended_items & actual_items)
        precision = hits / max(len(recommended_items), 1)
        recall = hits / max(len(actual_items), 1)
        hit = 1.0 if hits > 0 else 0.0

        metrics.append({"precision": precision, "recall": recall, "hit": hit})

    return metrics
