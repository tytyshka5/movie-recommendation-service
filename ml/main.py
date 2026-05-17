import logging

from fastapi import FastAPI, HTTPException

from trainer import train


def configure_logging() -> None:
    logging.basicConfig(
        level=logging.INFO,
        format="%(asctime)s %(levelname)s [%(name)s] %(message)s",
    )


configure_logging()
logger = logging.getLogger(__name__)

app = FastAPI(title="Recommendation ML Service")


@app.get("/health")
def health() -> dict[str, str]:
    return {"status": "ok"}


@app.post("/train")
def train_model() -> dict[str, int | str]:
    try:
        result = train()
    except Exception as exc:
        logger.exception("Training pipeline failed")
        raise HTTPException(status_code=500, detail="training failed") from exc

    return {
        "status": "ok",
        "message": "model trained",
        "users_processed": int(result.get("users", 0)),
        "recommendations_saved": int(result.get("recommendations", 0)),
        "similar_movies_saved": int(result.get("similar_movies", 0)),
    }
