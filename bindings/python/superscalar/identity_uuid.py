"""UUID scalar (Identity.UUID). Canonical form is compact base62.

Note: Python services import
``normalize_identity_uuid`` from this module path directly, so the module is
preserved (not folded into ``__init__``).
"""

from __future__ import annotations

import uuid as _uuidlib
from typing import TYPE_CHECKING

from . import _native

if TYPE_CHECKING:
    from . import ValidationError

_NAME = "Identity.UUID"


def normalize_identity_uuid(input_value: str) -> str:
    """Normalize a UUID (canonical or base62) to compact base62. Raises on bad input."""
    # Strip surrounding whitespace to match the old pure-Python impl (main:identity_uuid.py:41).
    # Go/TS bindings never stripped, so this stays in the Python binding, not the shared core.
    return _native.normalize(_NAME, input_value.strip())


def parse_identity_uuid(input_value: str) -> str:
    """Parse a UUID from canonical or base62 form to compact base62. Raises on bad input."""
    return _native.parse(_NAME, input_value.strip())


def parse_identity_uuid_to_uuid(input_value: str | _uuidlib.UUID) -> _uuidlib.UUID:
    """Parse Identity.UUID input into a stdlib UUID for database binding."""
    if isinstance(input_value, _uuidlib.UUID):
        return input_value
    if not isinstance(input_value, str):
        raise ValueError("Identity.UUID input must be a string or uuid.UUID")

    return _uuidlib.UUID(_native.uuid_to_hyphenated(input_value.strip()))


def identity_uuid_from_bytes(value: bytes) -> str:
    """Return compact base62 for 16 UUID bytes in network order."""
    return _native.uuid_from_bytes(value)


def validate_identity_uuid(input_value: str) -> list[ValidationError]:
    """Validate a UUID-like string; empty list if valid, else one error."""
    from . import ValidationError

    try:
        _native.validate(_NAME, input_value.strip())
    except ValueError as exc:
        return [ValidationError(validator="custom", message=str(exc))]
    return []
