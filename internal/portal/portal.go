// Package portal implements captive-portal detection, login and logout.
//
// Security invariants (not overridable by configuration):
//   - Login is allowed only over HTTPS with full certificate verification.
//   - Credentials are sent only to the configured login_url host.
//   - Redirects are never followed, so cross-host redirects can neither
//     receive credentials nor be used to exfiltrate them.
//   - CAPTCHA / OTP challenges are detected and reported, never solved.
package portal
