import pandas as pd

from evaluator import evaluate, hit_rate, precision_at_k, recall_at_k


def test_evaluator_returns_zero_for_tiny_empty_dataset():
    recommendations = pd.DataFrame(columns=["user_id", "movie_id", "rank"])
    interactions = pd.DataFrame(columns=["user_id", "movie_id"])

    assert precision_at_k(recommendations, interactions, k=10) == 0.0
    assert recall_at_k(recommendations, interactions, k=10) == 0.0
    assert hit_rate(recommendations, interactions, k=10) == 0.0

    metrics = evaluate(recommendations, interactions, k=10)

    assert metrics == {
        "precision@10": 0.0,
        "recall@10": 0.0,
        "hit_rate": 0.0,
    }


def test_evaluator_handles_small_non_empty_dataset():
    recommendations = pd.DataFrame(
        [
            {"user_id": 1, "movie_id": 10, "rank": 1},
            {"user_id": 1, "movie_id": 20, "rank": 2},
        ]
    )
    interactions = pd.DataFrame(
        [
            {"user_id": 1, "movie_id": 20},
            {"user_id": 1, "movie_id": 30},
        ]
    )

    assert precision_at_k(recommendations, interactions, k=2) == 0.5
    assert recall_at_k(recommendations, interactions, k=2) == 0.5
    assert hit_rate(recommendations, interactions, k=2) == 1.0
