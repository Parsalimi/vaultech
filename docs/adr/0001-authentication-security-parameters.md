# ADR 0001: Authentication security parameters

**Status:** Accepted  
**Date:** 2026-12-08

## Decision

The MVP authentication implementation uses these parameters:

| Parameter | Decision |
|---|---|
| Password hashing | bcrypt, cost 12; only the resulting hash is persisted |
| Password length | Minimum 12 Unicode characters; maximum 128 Unicode characters |
| Password blocklist | Reject a small built-in list of common passwords and passwords equal to the normalized username/email |
| Activation token | 32 bytes from the OS CSPRNG, URL-safe base64, digest persisted, TTL 24 hours, single use |
| Reset token | 32 bytes from the OS CSPRNG, URL-safe base64, digest persisted, TTL 1 hour, single use |
| Session idle TTL | 30 minutes, refreshed on authenticated activity |
| Session absolute TTL | 24 hours from creation; idle refresh cannot extend it |
| Session cookie | `HttpOnly`, `SameSite=Lax`, `Secure` in production, `Path=/` |
| CSRF | Same-origin validation plus random CSRF cookie and matching `X-CSRF-Token` header for browser mutations |
| Login throttling | Per normalized identifier plus IP: 5 failures per 15 minutes |
| Reset/activation throttling | Per normalized identifier plus IP: 3 requests per hour; responses remain non-enumerating |
| Delivery | Tokens are delivered only through verified institutional email; the implementation never logs or returns them |

The clock is injected into password/session/token services so expiry and throttling tests do not depend on wall time.

## Consequences

The parameters are configurable through `auth.SecurityConfig`. A production delivery adapter must be supplied before activation/reset emails are enabled; the default adapter is a no-op that preserves the no-token-leak guarantee.
