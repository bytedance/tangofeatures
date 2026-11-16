# Contributing to TangoFeatures

We are happy to accept patches and contributions to this project.

TangoFeatures is a small Go library designed to work across multiple environments (standard Go, Tango, and different Go/Tango versions). When contributing, please keep backward compatibility and API stability in mind.

## Contributor License Agreement

Contributions to this project must be accompanied by a Contributor License Agreement (CLA).

If you contribute through the public Git hosting platform (e.g. the GitHub mirror), the automated CLA check will guide you through the process.

## Changes Accepted

Please file an issue before doing substantial work. This helps avoid duplicate effort and provides a place to discuss design trade-offs.

In general:

- Keep changes minimal and focused.
- Avoid introducing hard dependencies on Tango-only APIs. If a feature requires Tango internals, isolate it via build tags and/or runtime checks.
- For unsupported features or versions, prefer returning an error (or a safe zero value) instead of panicking.

## Code Style

- Go code must be formatted with `gofmt`.
- Keep formatting-only churn minimal.
- Comments and commit messages should be written in English.

## Testing

Run tests locally before sending a change for review:

```bash
go test ./...
```

Some tests/features may be skipped automatically when running in a non-Tango environment.

If you add a new feature, please include targeted tests and keep them robust across different Tango/Go versions.

## Documentation

If your change affects user-facing behavior, please update documentation accordingly. This repository maintains both English and Chinese README files (`README.md` and `README-ch.md`).

## Issues

We use the issue tracker of the public mirror to track public bugs. Please provide:

- your Go/Tango version,
- OS/architecture,
- a minimal reproducer,
- expected vs. actual behavior.
