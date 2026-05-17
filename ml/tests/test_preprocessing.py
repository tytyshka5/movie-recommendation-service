import pandas as pd

from preprocessing import build_user_item_matrix


def test_build_user_item_matrix_deduplicates_and_fills_missing_values():
    interactions = pd.DataFrame(
        [
            {"user_id": 1, "movie_id": 10, "score": 4.0},
            {"user_id": 1, "movie_id": 10, "score": 5.0},
            {"user_id": 1, "movie_id": 20, "score": 3.0},
            {"user_id": 2, "movie_id": 10, "score": 2.0},
            {"user_id": 2, "movie_id": 30, "score": None},
        ]
    )

    matrix = build_user_item_matrix(interactions)

    assert matrix.loc[1, 10] == 5.0
    assert matrix.loc[1, 20] == 3.0
    assert matrix.loc[2, 10] == 2.0
    assert matrix.loc[2, 20] == 0.0
    assert 30 not in matrix.columns
