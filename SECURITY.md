# Security Policy

## Supported Versions

Only the latest release receives security fixes. Older releases are not maintained.

Table: Supported versions

| Version | Supported |
|---|---|
| Latest release | Yes |
| Earlier releases | No |

## Reporting a Vulnerability

Do not open a public GitHub issue for security vulnerabilities.

Report vulnerabilities privately through GitHub's private vulnerability reporting:

1. Open the **Security** tab of this repository on GitHub.
2. Select **Report a vulnerability** (under **Advisories**) and submit the report.

When reporting, include as much of the following information as possible:

- Affected `backscratcher` version (`backscratcher --version`) and OS / architecture
- Steps to reproduce or a proof of concept
- Affected components (target `--mcp`, `bridge`, `connect`, `session`, `ssh-pass`, or bundled skills) and estimated impact

For the security model, startup restriction options, and operational hardening, see the [Operations Guide](docs/en/operations.md).
