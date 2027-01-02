"""Conversions between Identity.UUID and the standard UUID type."""

import uuid

import pytest
from superscalar import identity_uuid_from_bytes, parse_identity_uuid_to_uuid

CANONICAL = "123e4567-e89b-12d3-a456-426614174000"
CANONICAL_BASE62 = "YQJpYwUwvbaLOwTUr4thA"


@pytest.mark.parametrize(
    ("input_value", "expected"),
    [
        (CANONICAL, uuid.UUID(CANONICAL)),
        (CANONICAL_BASE62, uuid.UUID(CANONICAL)),
        (uuid.UUID(CANONICAL), uuid.UUID(CANONICAL)),
    ],
)
def test_parse_identity_uuid_to_uuid_accepted(input_value, expected) -> None:
    assert parse_identity_uuid_to_uuid(input_value) == expected


@pytest.mark.parametrize("input_value", ["", "invalid-uuid"])
def test_parse_identity_uuid_to_uuid_rejected(input_value: str) -> None:
    with pytest.raises(ValueError):
        parse_identity_uuid_to_uuid(input_value)

@pytest.mark.parametrize("size", [0, 15, 17])
def test_identity_uuid_from_bytes_rejects_wrong_length(size: int) -> None:
    with pytest.raises(ValueError, match="16 bytes"):
        identity_uuid_from_bytes(bytes(size))
