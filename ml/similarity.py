import logging

import numpy as np
import pandas as pd
from sklearn.metrics.pairwise import cosine_similarity


logger = logging.getLogger(__name__)


def calculate_item_similarity(user_item_matrix: pd.DataFrame) -> pd.DataFrame:
    logger.info("Calculating item-item cosine similarity")

    if user_item_matrix.empty:
        logger.warning("User-item matrix is empty; similarity matrix will be empty")
        return pd.DataFrame(dtype=float)

    item_user_matrix = user_item_matrix.T
    similarity_values = cosine_similarity(item_user_matrix)
    similarity_values = np.clip(similarity_values, 0.0, 1.0)

    similarity_df = pd.DataFrame(
        similarity_values,
        index=item_user_matrix.index,
        columns=item_user_matrix.index,
    )

    logger.info("Similarity matrix shape: %s", similarity_df.shape)
    return similarity_df
