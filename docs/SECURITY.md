# Security

Authentication parameters are accepted in [ADR 0001](adr/0001-authentication-security-parameters.md). The ADR defines password hashing, credential bounds, token entropy and TTLs, session lifetimes, cookie and CSRF policy, throttling, and delivery boundaries.

Review authors remain linked internally through `student_user_id`; public review responses must omit that field. Database uniqueness prevents duplicate reviews per offering. Review status controls aggregation: only `published` rows are eligible.

Secrets remain environment-provided. Credentials and one-time tokens must never be written to logs, URLs, JSON responses, or error messages.
