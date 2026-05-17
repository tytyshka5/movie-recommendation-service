import pandas as pd

from recommender import generate_recommendations


def test_generate_recommendations_excludes_watched_movies():
    user_item_matrix = pd.DataFrame(
        {
            10: [5.0],
            20: [0.0],
            30: [0.0],
        },
        index=[1],
    )
    similarity_matrix = pd.DataFrame(
        {
            10: [1.0, 0.9, 0.2],
            20: [0.9, 1.0, 0.1],
            30: [0.2, 0.1, 1.0],
        },
        index=[10, 20, 30],
    )

    recommendations = generate_recommendations(user_item_matrix, similarity_matrix, top_n=2)

    assert not recommendations.empty
    assert 10 not in set(recommendations["movie_id"])
    assert recommendations.iloc[0]["movie_id"] == 20
    assert recommendations.iloc[0]["rank"] == 1
