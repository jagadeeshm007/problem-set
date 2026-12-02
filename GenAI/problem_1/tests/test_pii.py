import pathlib
import sys

import pytest

sys.path.insert(0, str(pathlib.Path(__file__).resolve().parents[1] / "src"))
import pii  # noqa: E402


def types(text):
    return [(e.type, e.text) for e in pii.detect(text)]


@pytest.mark.parametrize("digits,ok", [
    ("234123412346", True), ("987654321096", True), ("456789123451", True),
    ("234123412347", False), ("234123412345", False),
])
def test_verhoeff(digits, ok):
    assert pii.verhoeff_valid(digits) is ok


@pytest.mark.parametrize("digits,ok", [
    ("4111111111111111", True), ("5555555555554444", True), ("378282246310005", True), ("4111111111111112", False),
])
def test_luhn(digits, ok):
    assert pii.luhn_valid(digits) is ok


def test_detect_each_type():
    text = ("Mail jane.doe@acme.co.in or call +91 98765 43210. Aadhaar 2341 2341 2346, PAN ABCPE1234F, "
            "card 4111-1111-1111-1111, pay via jane@okaxis, server 10.20.30.40.")
    assert types(text) == [
        ("EMAIL", "jane.doe@acme.co.in"),
        ("PHONE_IN", "+91 98765 43210"),
        ("AADHAAR", "2341 2341 2346"),
        ("PAN", "ABCPE1234F"),
        ("CARD", "4111-1111-1111-1111"),
        ("UPI", "jane@okaxis"),
        ("IPV4", "10.20.30.40"),
    ]


def test_offsets_are_exact():
    text = "id: 9876 5432 1096 end"
    (e,) = pii.detect(text)
    assert text[e.start:e.end] == e.text == "9876 5432 1096"


@pytest.mark.parametrize("text", [
    "aadhaar 2341 2341 2347",          # bad Verhoeff checksum
    "aadhaar 1234 5678 9012",          # starts with 1 (and bad checksum)
    "card 4111 1111 1111 1112",        # bad Luhn
    "PAN ABCDE1234F",                  # 4th char D is not a valid holder type
    "call 12345 67890",                # Indian mobiles start with 6-9
    "version 1.2.3.4.5 and 999.1.1.1",  # not IPv4
    "order #9876543210123456789",      # long digit run: no phone/card inside it
])
def test_no_false_positives(text):
    assert pii.detect(text) == []


def test_phone_formats():
    for p in ["9876543210", "+919876543210", "+91-98765-43210", "098765 43210"]:
        assert types(f"call {p} now") == [("PHONE_IN", p)], p


def test_overlap_resolution_prefers_longer_and_priority():
    # A 12-digit valid Aadhaar must not ALSO be reported as a 10-digit phone inside it.
    assert types("9876 5432 1096") == [("AADHAAR", "9876 5432 1096")]
    # UPI vs email: an @handle without a dot-TLD is UPI; with a TLD it's an email.
    assert types("pay 9876543210@ybl or a@b.com") == [("UPI", "9876543210@ybl"), ("EMAIL", "a@b.com")]


def test_mask_redact():
    assert pii.mask("Hi jane@acme.in, PAN ABCPE1234F") == "Hi [EMAIL], PAN [PAN]"


def test_mask_partial():
    assert pii.mask("card 4111 1111 1111 1111", "partial") == "card XXXX XXXX XXXX 1111"
    assert pii.mask("aadhaar 2341 2341 2346", "partial") == "aadhaar XXXX XXXX 2346"
    assert pii.mask("mail jane.doe@acme.in", "partial") == "mail j*******@acme.in"
    assert pii.mask("PAN ABCPE1234F", "partial") == "PAN XXXXXX234F"
    with pytest.raises(ValueError):
        pii.mask("x", "rot13")


def test_pseudonymizer_roundtrip():
    p = pii.Pseudonymizer()
    src = "jane@acme.in emailed bob@acme.in; later jane@acme.in called +91 98765 43210."
    anon = p.anonymize(src)
    assert anon == "<EMAIL_1> emailed <EMAIL_2>; later <EMAIL_1> called <PHONE_IN_1>."
    # consistent across calls
    assert p.anonymize("cc bob@acme.in") == "cc <EMAIL_2>"
    llm_reply = "I'll write to <EMAIL_1> and copy <EMAIL_2>; phone <PHONE_IN_1>."
    assert p.deanonymize(llm_reply) == "I'll write to jane@acme.in and copy bob@acme.in; phone +91 98765 43210."
    # unknown placeholders are left alone (the model may invent them)
    assert p.deanonymize("<EMAIL_9>") == "<EMAIL_9>"
