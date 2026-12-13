# Security policy

## Supported versions

Security fixes apply to the latest release on the `main` branch.

| Version | Supported |
|---|---|
| 1.5.x | Yes |
| < 1.5 | No |

## Reporting a vulnerability

Do not open a public GitHub issue for a security vulnerability.

Use [GitHub Private Vulnerability Reporting](https://github.com/nrshafi/nanoclick-go/security/advisories/new) to submit a report directly to the maintainers. Include:

- A description of the issue and its impact
- Reproduction steps or a minimal proof of concept
- Affected version and Windows build

We will acknowledge reports within 5 business days and coordinate a fix before public disclosure.

## Windows security notes

NanoClick Go uses standard Win32 input APIs (`SendInput`, `WH_KEYBOARD_LL`, `WH_MOUSE_LL`, and `GetPixel`). Two Windows behaviors are expected:

- **UIPI elevation boundaries.** NanoClick Go builds with `asInvoker` by default. Windows blocks unelevated processes from sending synthetic input into elevated windows (such as Task Manager or an Administrator terminal). NanoClick Go does not attempt to bypass UIPI; run it elevated only if you intentionally target an elevated window.
- **SmartScreen and antivirus alerts.** Unsigned Go binaries that call `SendInput` and install low-level input hooks can trigger heuristic warnings in Windows Defender SmartScreen or third-party antivirus tools. Release artifacts include a `SHA256SUMS.txt` file, and you can build from source with `.\scripts\build-windows.ps1`.
