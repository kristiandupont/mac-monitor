# `internal/auth` AGENTS.md

**Purpose**: Password hashing and session tokens for remote access to the dashboard.

**Notes**:
- PBKDF2-SHA256 from the stdlib (no extra dependency). The iteration count is stored in the hash, so it can be raised without invalidating old hashes.
- `SessionToken` is an HMAC keyed by the stored hash, not a random server-side session: no state to persist, and setting a new password logs out every device.

**Key Files**:
- `password.go`: `HashPassword`, `CheckPassword`, `SessionToken`.

**Relationships**: Used by `internal/server` (login, cookie check) and `cmd/mac-monitor` (hashing the password entered in the menu).
