# 0014. PIN lockout: device 5, IP 20, per event

- Status: Accepted
- Date: 2026-11-11

## Context

FR-G3 protects an event's PIN against guessing. The first version locked both the device and its IP after 5 wrong PINs. Guests at a venue usually share one Wi-Fi IP, so a few guests mistyping the PIN locked out everyone at the venue. A lock check that ran before the slow PIN compare also let a burst of concurrent guesses through.

## Decision

- Counters are kept per event, for each device token and for each client IP.
- A device is locked for 15 minutes after 5 wrong PINs. An IP is locked for 15 minutes after 20 wrong PINs. Each key locks only on its own limit; a device reaching 5 does not lock the IP.
- Before the PIN is compared, a try is reserved atomically on the device key and then on the IP key (the device try is given back if the IP refuses), so concurrent guesses can never exceed the limits. A correct PIN clears the device counter and gives the IP's reserved try back, so successful joins never use up the venue's budget.
- The response carries `attemptsLeft`, the smaller of the device's and the IP's remaining tries.
- The client IP is the last `X-Forwarded-For` hop only when `TRUST_PROXY=true`; otherwise it is the connection's address. Behind CloudFront the API must run with `TRUST_PROXY=true`, or all guests share the proxy's IP.

## Consequences

- One guest's mistakes no longer lock a whole venue; a determined guesser on one IP gets at most 20 tries per event per 15 minutes.
- The IP counter keys IPv6 clients by their /64 prefix, and IPv4-mapped IPv6 addresses count as IPv4, so rotating addresses inside one /64 does not reset the budget. A general rate limiter (SEC-4) is separate work.
- The repository needs an atomic reserve step; the MongoDB adapter (T-094) must implement it with a conditional update.
