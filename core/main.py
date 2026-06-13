from fastapi import FastAPI, HTTPException
from pydantic import BaseModel
from typing import List, Dict
import spacy
from langdetect import detect, DetectorFactory
from sentence_transformers import SentenceTransformer, util
import torch

DetectorFactory.seed = 0

embedding_model = SentenceTransformer("paraphrase-multilingual-mpnet-base-v2")

app = FastAPI()

SUPPORTED_MODELS = {
    "en": spacy.load("en_core_web_sm"),
}


# --------------------
#  Анализ текста
# --------------------

class AnalyzeRequest(BaseModel):
    text: str


def get_nlp_for_lang(lang: str):
    if lang not in SUPPORTED_MODELS:
        raise HTTPException(status_code=400, detail=f"Language '{lang}' is not supported.")
    return SUPPORTED_MODELS[lang]


def extract_tokens(doc, lang: str):
    """
    Извлекает токены, но при этом сохраняет оригинальные фрагменты слов,
    даже если spaCy их разделил (например, gonna -> gon + na).
    """
    token_ent_labels = {token.idx: token.ent_type_ for token in doc if token.ent_type_}
    tokens = []
    prev_end = -1
    buffer = None

    for i, sent in enumerate(doc.sents):
        for token in sent:
            if not token.is_alpha:
                continue

            # если токен идёт подряд без пробела — склеиваем (например "gon" + "na")
            if prev_end == token.idx and buffer is not None:
                buffer["original"] += token.text
                buffer["lemma"] += token.lemma_.lower()
                buffer["is_merged"] = True
            else:
                # если есть буфер — сохраняем
                if buffer:
                    tokens.append(buffer)
                buffer = {
                    "lemma": token.lemma_.lower(),
                    "pos": token.pos_,
                    "original": token.text,
                    "context_index": i,
                    "label": token_ent_labels.get(token.idx) or None,
                    "lang": lang,
                    "is_merged": False,
                }

            prev_end = token.idx + len(token)

        # сохраняем последний токен в предложении
        if buffer:
            tokens.append(buffer)
            buffer = None

    return tokens


def extract_contexts(doc):
    return [{"index": i, "text": sent.text.strip()} for i, sent in enumerate(doc.sents)]

@app.post("/tokens")
def get_tokens(req: AnalyzeRequest):
    lang = detect(req.text)
    nlp = get_nlp_for_lang(lang)
    doc = nlp(req.text)

    tokens = extract_tokens(doc, lang)
    return {"tokens": tokens, "lang": lang}


@app.post("/tokens_with_context")
def tokens_with_context(req: AnalyzeRequest):
    lang = detect(req.text)
    nlp = get_nlp_for_lang(lang)
    doc = nlp(req.text)

    tokens = extract_tokens(doc, lang)
    contexts = extract_contexts(doc)

    return {
        "contexts": contexts,
        "tokens": tokens,
        "lang": lang
    }



# --------------------
#  Модели
# --------------------

class LemmasRequest(BaseModel):
    lemmas: List[str]


class TopicEmbeddingResponse(BaseModel):
    embedding: List[float]  # усреднённый вектор темы


class FilterByTopicRequest(BaseModel):
    lemmas: List[str]
    embedding: List[float]
    threshold: float = 0.5


class FilterResult(BaseModel):
    passed: List[Dict]
    failed: List[Dict]


# --------------------
#  1. Кодирование и усреднение темы
# --------------------

@app.post("/encode_lemmas", response_model=TopicEmbeddingResponse)
def encode_lemmas(req: LemmasRequest):
    """
    Принимает массив лемм и возвращает усреднённый вектор (embedding) темы.
    """
    embeddings = embedding_model.encode(req.lemmas, convert_to_tensor=True)
    mean_emb = embeddings.mean(dim=0)
    return TopicEmbeddingResponse(embedding=mean_emb.tolist())


# --------------------
# 2. Фильтр слов по embedding
# --------------------

@app.post("/filter_by_topic", response_model=FilterResult)
def filter_by_topic(req: FilterByTopicRequest):
    """
    Принимает леммы и один усреднённый вектор темы,
    возвращает какие слова проходят порог threshold.
    """
    topic_emb = torch.tensor(req.embedding)
    passed, failed = [], []

    for lemma in req.lemmas:
        word_emb = embedding_model.encode(lemma, convert_to_tensor=True)
        sim = util.cos_sim(word_emb, topic_emb).item()
        token_with_score = {"lemma": lemma, "similarity": sim}

        if sim >= req.threshold:
            passed.append(token_with_score)
        else:
            failed.append(token_with_score)

    return FilterResult(passed=passed, failed=failed)
