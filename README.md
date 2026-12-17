<div align="center">

<img src=".github/assets/banner.svg" alt="M-Ultimate Eye of God — CLI" width="100%">

<img alt="status v0.1-dev" src="https://img.shields.io/badge/status-v0.1--dev-00ff9c?style=for-the-badge&labelColor=0a0e14"> <img alt="licence Apache--2.0" src="https://img.shields.io/badge/licence-Apache--2.0-5fafff?style=for-the-badge&labelColor=0a0e14"> <img alt="lang Go" src="https://img.shields.io/badge/lang-Go-30363d?style=for-the-badge&labelColor=0a0e14&logo=go&logoColor=white"> <a href="https://github.com/M-ultimate/multimate-cli/actions"><img alt="CI" src="https://img.shields.io/github/actions/workflow/status/M-ultimate/multimate-cli/ci.yml?branch=main&style=for-the-badge&labelColor=0a0e14&label=ci"></a>

**`multimate-cli`** · Command line for operators

</div>

---

```console
┌──(root㉿eog)-[~/multimate-cli]
└─# multimate agent list
ID                                    KIND   STATUS   VERSION    LAST HEARTBEAT
01a282a6-4428-7030-8a9c-1d4a630e9681  agent  online   0.1.0-dev  4s ago
01a280af-33e4-75ea-a8b0-bf44b55dd9d0  agent  revoked  0.1.0-dev  2026-12-16 21:08
```

## ⟦ about ⟧

`multimate`, written in Go with the standard library only, talks to the core through the public REST API.

## ⟦ features ⟧

| | |
|---|---|
| **`Sessions`** | Bearer token stored 0600 in your config directory |
| **`Inventory`** | `asset list`, `asset inspect`, `topology` |
| **`Agents`** | `agent list`, `agent revoke --reason` (audited) |
| **`Enrollment`** | `enroll-token create` writes the CA file and prints the agent command |
| **`Audit`** | `audit search`, `audit verify` |
| **`Editions`** | Unavailable modules fail with `MU-CAP-001` |

## ⟦ install ⟧

```bash
go install github.com/M-ultimate/multimate-cli/cmd/multimate@latest
```

## ⟦ usage ⟧

**[+]** Log in

```bash
multimate login --server http://127.0.0.1:8080 --user admin
```

**[+]** List assets

```bash
multimate asset list --kind server
```

**[+]** Issue an enrollment token

```bash
multimate enroll-token create --component agent
```

**[+]** Revoke an agent

```bash
multimate agent revoke <id> --reason "stolen laptop"
```

**[+]** Verify the audit chain

```bash
multimate audit verify
```

## ⟦ layout ⟧

```text
cmd/multimate     entry point
internal/api      REST client
```

> [!NOTE]
> No third-party dependency: easy to audit and to cross-compile.

## ⟦ ecosystem ⟧

| repo | role | |
|---|---|---|
| 🟢 [`multimate-contracts`](https://github.com/M-ultimate/multimate-contracts) | Single source of truth for every interface |  |
| 🟢 [`multimate-core`](https://github.com/M-ultimate/multimate-core) | Control plane: PKI, mTLS, RBAC, hash-chained audit |  |
| 🟢 [`multimate-agent`](https://github.com/M-ultimate/multimate-agent) | Zero-shell Linux agent over mutual TLS |  |
| 🟢 [`multimate-collector`](https://github.com/M-ultimate/multimate-collector) | Agentless SNMPv3, Syslog and LLDP collection |  |
| 🟢 [`multimate-console`](https://github.com/M-ultimate/multimate-console) | Web command center |  |
| 🟢 [`multimate-cli`](https://github.com/M-ultimate/multimate-cli) | Command line for operators |  ◀ you are here |
| 🟢 [`multimate-plugin-sdk`](https://github.com/M-ultimate/multimate-plugin-sdk) | Build, sign and verify plugins |  |
| 🟢 [`multimate-plugins-community`](https://github.com/M-ultimate/multimate-plugins-community) | Community plugins and examples |  |
| 🟢 [`multimate-docs`](https://github.com/M-ultimate/multimate-docs) | Specification, decisions, diagrams |  |
| 🟢 [`multimate-deployment`](https://github.com/M-ultimate/multimate-deployment) | Install, lab and end-to-end test |  |

## ⟦ responsible use ⟧

> [!WARNING]
> M-Ultimate Eye of God is a **governance and administration platform for infrastructure you own or are explicitly authorised to manage**. Discovery only targets declared ranges, every action is authenticated, approved and recorded in a hash-chained audit log. Using it against systems without authorisation is illegal and outside the scope of this project.

## ⟦ contribute ⟧

```text
[1] read CONTRIBUTING.md        [2] make check must pass
[3] sign the CLA (bot asks)    [4] security issues → SECURITY.md, never public issues
```

<div align="center">

<sub><code>M-ULTIMATE // EYE OF GOD</code> · Apache-2.0 · <a href="https://github.com/M-ultimate">github.com/M-ultimate</a></sub>

</div>
