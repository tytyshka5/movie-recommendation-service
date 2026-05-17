import pandas as pd

from similarity import calculate_item_similarity


def test_calculate_item_similarity_returns_cosine_matrix():
    matrix = pd.DataFrame(
        {
            10: [5.0, 0.0],
            20: [5.0, 0.0],
            30: [0.0, 4.0],
        },
        index=[1, 2],
    )

    similarity = calculate_item_similarity(matrix)

    assert similarity.shape == (3, 3)
    assert similarity.loc[10, 10] == 1.0
    assert similarity.loc[10, 20] == 1.0
    assert similarity.loc[10, 30] == 0.0
