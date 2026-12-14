# Threat model

The detector consumes client-controlled HTTP header names and values. Applications
supply trusted Blade templates and configuration. Device results can select
presentation branches. Authentication and authorization require independent checks.

## Input and work limits

- The prepared User-Agent retains at most 500 bytes after PHP-style trimming and
  fallback header joining. Joining holds references to eight existing values and
  copies at most 500 bytes. Header strings can contain arbitrary bytes.
- Header names are normalized through a 32-byte buffer. Longer names are only
  checked for the CloudFront prefix. Duplicate headers replace preceding values.
- Accept and Ua-Cpu are searched in place for fixed strings. Work is linear in
  the received header bytes. Configure an HTTP server or proxy header size limit
  to bound total header processing.
- All 193 patterns are fixed and compiled once using Go's RE2-compatible regexp
  engine. Five lookaheads use linear scans of the prepared User-Agent. Wiko's
  negative lookahead is expressed with character classes and end-of-input checks.
  The pinned rules contain no backreferences.
- The detector retains the prepared User-Agent and verdicts. There is no
  process-wide cache of request values. Middleware binds the detector to the
  request context. Verdicts are safe for concurrent renders.

## Application responsibilities

Send CloudFront flags through a trusted proxy if they affect presentation. A
client can spoof any detection input. Key shared HTML caches by each verdict
the template uses, or keep those responses private. The detector never emits
header bytes to HTML. Use the security policy for vulnerability reports.
