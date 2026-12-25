// Package redact masks secret-like environment values before they are
// rendered or logged. Same approach as ctop's redact package, written
// fresh for actop.
package redact

import "regexp"

// Redacted is the placeholder shown in place of a secret value.
const Redacted = "[REDACTED]"

// secretKeyPattern matches env var names that commonly hold credentials.
// Short words like PASS, PAT or KEY match only as underscore-delimited tokens
// so that names like COMPASS_URL, PATH or KEYBOARD_LAYOUT stay visible; when
// in doubt the pattern errs on the side of redacting.
var secretKeyPattern = regexp.MustCompile(`(?i)(secret|passwd|password|passphrase|pgpass|(^|_)(pass|pwd|pw|pat|key)(_|$)|token|api_?key|access_?key|private_?key|credential|auth|dsn|cert|cookie|jwt|webhook|conn(ection)?_?str)`)

// secretValuePatterns match values that carry credentials whatever the key is
// called.
var secretValuePatterns = []*regexp.Regexp{
	// Connection strings, e.g. postgres://user:pass@host/db. The user part is
	// optional: redis://:pass@host and amqp://:pass@host are the usual shape
	// for Redis, Celery and AMQP, and dropping them leaks the password.
	regexp.MustCompile(`://[^/@\s]*:[^@\s]+@`),
	// A token in place of the user. Told from a mere user name by its length.
	regexp.MustCompile(`://[^/@\s:]{20,}@`),
	// Settings inside the value: libpq and ADO.NET connection strings, Java
	// properties, URL queries.
	regexp.MustCompile(`(?i)(password|passwd|pwd|secret|token|(account|access|api)_?key|[?&]sig)\s*=\s*[^\s;&]`),
	// Well-known token formats (GitHub, GitLab, Slack, Stripe, Anthropic and
	// OpenAI, AWS) and PEM private keys.
	regexp.MustCompile(`\b(gh[opsur]_|github_pat_|glpat-|xox[a-z]-|[rs]k_live_|sk-)[A-Za-z0-9_-]{8,}|\bAKIA[A-Z0-9]{16}\b|-----BEGIN [A-Z ]*PRIVATE KEY`),
}

// Env returns the value of a single KEY=VALUE pair, masked if the key looks
// secret-like or the value embeds credentials.
func Env(key, value string) string {
	if value == "" {
		return value
	}
	if secretKeyPattern.MatchString(key) {
		return Redacted
	}
	for _, p := range secretValuePatterns {
		if p.MatchString(value) {
			return Redacted
		}
	}
	return value
}
