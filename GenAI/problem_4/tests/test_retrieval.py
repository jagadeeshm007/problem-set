import math
import pathlib
import sys

import pytest

sys.path.insert(0, str(pathlib.Path(__file__).resolve().parents[1] / "src"))
import retrieval as r  # noqa: E402

DOCS = {
    "evt_signup": ("user_signup event fires when a user completes registration", {"team": "growth"}),
    "evt_login": ("user_login event fires on every successful login", {"team": "growth"}),
    "evt_cart": ("add_to_cart event with sku and price fields", {"team": "commerce"}),
    "err_5003": ("error E5003 payment gateway timeout retry the payment", {"team": "commerce"}),
    "faq_retry": ("how to retry failed payments and refunds", {"team": "support"}),
}


@pytest.fixture
def index():
    idx = r.BM25()
    for doc_id, (text, md) in DOCS.items():
        idx.add(doc_id, text, md)
    return idx


def test_tokenize():
    assert r.tokenize("The user_signup-v2 Event, is FIRED!") == ["user", "signup", "v2", "event", "fired"]


def test_exact_bm25_score(index):
    # recompute the formula independently for one doc/query
    toks = {d: r.tokenize(t) for d, (t, _) in DOCS.items()}
    N, avgdl = len(toks), sum(map(len, toks.values())) / len(toks)

    def score(doc, terms, k1=1.5, b=0.75):
        s = 0.0
        for t in set(terms):
            tf = toks[doc].count(t)
            if not tf:
                continue
            n = sum(t in v for v in toks.values())
            idf = math.log(1 + (N - n + 0.5) / (n + 0.5))
            s += idf * tf * (k1 + 1) / (tf + k1 * (1 - b + b * len(toks[doc]) / avgdl))
        return s

    got = dict(index.search("retry payment", k=5))
    for doc in ("err_5003", "faq_retry"):
        assert got[doc] == pytest.approx(score(doc, ["retry", "payment"]))
    assert list(got) == ["err_5003", "faq_retry"]  # sorted by score


def test_identifier_lookup(index):
    assert index.search("E5003")[0][0] == "err_5003"
    assert index.search("signup")[0][0] == "evt_signup"


def test_no_match_and_filters(index):
    assert index.search("kubernetes") == []
    hits = index.search("event", k=10, where={"team": "growth"})
    assert {d for d, _ in hits} == {"evt_signup", "evt_login"}
    assert index.search("retry", where={"team": "nobody"}) == []


def test_replace_document(index):
    index.add("evt_cart", "completely different text about refunds")
    assert "evt_cart" not in [d for d, _ in index.search("sku price")]
    assert index.search("refunds")[0][0] in {"evt_cart", "faq_retry"}


def test_query_terms_counted_once(index):
    assert index.search("retry retry retry") == index.search("retry")


def test_metrics():
    ranked = ["a", "b", "c", "d", "e"]
    assert r.precision_at_k(ranked, {"b", "d", "z"}, 4) == pytest.approx(0.5)
    assert r.recall_at_k(ranked, {"b", "d", "z"}, 4) == pytest.approx(2 / 3)
    assert r.recall_at_k(ranked, set(), 3) == 0.0
    assert r.mrr([(ranked, {"c"}), (ranked, {"a"}), (ranked, {"zz"})]) == pytest.approx((1 / 3 + 1 + 0) / 3)


def test_ndcg():
    grades = {"a": 3, "b": 2, "c": 0, "d": 1}
    assert r.ndcg_at_k(["a", "b", "d", "c"], grades, 4) == pytest.approx(1.0)
    dcg = (2**1 - 1) / math.log2(2) + (2**3 - 1) / math.log2(3) + (2**2 - 1) / math.log2(4)
    idcg = (2**3 - 1) / math.log2(2) + (2**2 - 1) / math.log2(3) + (2**1 - 1) / math.log2(4)
    assert r.ndcg_at_k(["d", "a", "b"], grades, 3) == pytest.approx(dcg / idcg)
    assert r.ndcg_at_k(["x"], {"x": 0}, 1) == 0.0
