"""PII detection and masking for text sent to (or returned from) LLMs. India-first:
Aadhaar (Verhoeff checksum), PAN, Indian mobile numbers, UPI IDs, plus email, cards (Luhn), IPv4.

See ../question.md for the exact rules.
"""

from __future__ import annotations

from dataclasses import dataclass

# Highest priority first. Used to break ties between overlapping matches of EQUAL length.
PRIORITY = ["AADHAAR", "CARD", "PAN", "EMAIL", "UPI", "PHONE_IN", "IPV4"]


@dataclass(frozen=True)
class Entity:
    type: str
    start: int  # index into the original text
    end: int    # exclusive
    text: str


def verhoeff_valid(digits: str) -> bool:
    """True if the digit string passes the Verhoeff checksum (used by Aadhaar)."""
    # TODO: implement
    return False


def luhn_valid(digits: str) -> bool:
    """True if the digit string passes the Luhn checksum (used by payment cards)."""
    # TODO: implement
    return False


def detect(text: str) -> list[Entity]:
    """Find all PII entities, sorted by start. Overlaps are resolved: the longer span wins;
    equal length -> higher PRIORITY wins."""
    # TODO: implement
    return []


def mask(text: str, style: str = "redact") -> str:
    """style="redact":  replace each entity with [TYPE]           e.g. [EMAIL]
    style="partial": keep the last 4 alphanumerics, replace other alphanumerics with X, keep separators
                     e.g. "4111 1111 1111 1111" -> "XXXX XXXX XXXX 1111"
                     emails keep the first character and the domain: "jane.doe@acme.in" -> "j*******@acme.in"
    Unknown style -> ValueError."""
    # TODO: implement
    return text


class Pseudonymizer:
    """Reversible masking for LLM round-trips: the same value always gets the same placeholder
    (<EMAIL_1>, <PHONE_IN_1>, <EMAIL_2>, ...) within one Pseudonymizer, so the model can still
    reason about "the same person". deanonymize() restores the originals in the model's output."""

    def __init__(self) -> None:
        # TODO: your state
        pass

    def anonymize(self, text: str) -> str:
        # TODO: implement
        return text

    def deanonymize(self, text: str) -> str:
        # TODO: implement
        return text
