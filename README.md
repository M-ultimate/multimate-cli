<div align="center">

<img src=".github/assets/banner.svg" alt="M-Ultimate Eye of God — CLI" width="100%">

<img alt="status: v0.1-dev" src="https://img.shields.io/badge/status-v0.1--dev-00ff9c?style=for-the-badge&labelColor=0a0e14"> <img alt="licence: Apache-2.0" src="https://img.shields.io/badge/licence-Apache--2.0-5fafff?style=for-the-badge&labelColor=0a0e14"> <img alt="lang: Go" src="https://img.shields.io/badge/lang-Go-30363d?style=for-the-badge&labelColor=0a0e14&logo=go&logoColor=white"> <a href="https://github.com/M-ultimate/multimate-cli/actions"><img alt="ci" src="https://img.shields.io/github/actions/workflow/status/M-ultimate/multimate-cli/ci.yml?branch=main&style=for-the-badge&labelColor=0a0e14&label=ci"></a>

</div>

# multimate-cli

multimate is the command line of M-Ultimate Eye of God. Written in Go with the standard library only, it talks to multimate-server through the public REST API: sessions, inventory, agents, enrollment tokens, topology and the audit log. Modules that are not installed fail with MU-CAP-001.

- [Homepage](https://github.com/M-ultimate) | [Source Code Repository](https://github.com/M-ultimate/multimate-cli) | [Documentation](https://github.com/M-ultimate/multimate-docs) | [Issues](https://github.com/M-ultimate/multimate-cli/issues) | [Edit this page](https://github.com/M-ultimate/multimate-docs/blob/main/tools/readme_kit.py)

## Packages & Binaries

- [multimate](#multimate)
  - [multimate](#multimate-1)

---

## multimate

Operator command line for the M-Ultimate REST API.

**Installed size:** `6.01 MB`  
**How to install:**

```bash
go install github.com/M-ultimate/multimate-cli/cmd/multimate@latest
```

<details>
<summary><b>Dependencies:</b></summary>

- libc6

</details>

### multimate

M-Ultimate Eye of God command line

```console
root@kali:~# multimate -h
M-Ultimate Eye of God command line

usage: multimate <command> [options]

  login                 open a session
  logout                close the session
  asset list|inspect    inventory
  agent list|revoke     enrolled agents and collectors
  enroll-token create   issue a one-time enrollment token
  topology              print the asset graph as edges
  audit search|verify   audit log
  version               print the version
  help, -h, --help      show this help

environment:
  MULTIMATE_SERVER      default server URL for login (http://127.0.0.1:8080)
  MULTIMATE_PASSWORD    password for login, instead of the prompt
```

```console
root@kali:~# multimate asset list -h
Usage of asset list:
  -kind string
    	filter by kind
  -limit int
    	page size (default 50)
  -q string
    	search text
```

---

## Ecosystem

| | repository | role |
|---|---|---|
| 🟢 | [`multimate-contracts`](https://github.com/M-ultimate/multimate-contracts) | Single source of truth for every interface |
| 🟢 | [`multimate-core`](https://github.com/M-ultimate/multimate-core) | Control plane: PKI, mTLS, RBAC, hash-chained audit |
| 🟢 | [`multimate-agent`](https://github.com/M-ultimate/multimate-agent) | Zero-shell Linux agent over mutual TLS |
| 🟢 | [`multimate-collector`](https://github.com/M-ultimate/multimate-collector) | Agentless SNMPv3, Syslog and LLDP collection |
| 🟢 | [`multimate-console`](https://github.com/M-ultimate/multimate-console) | Web command center |
| ◀ | [`multimate-cli`](https://github.com/M-ultimate/multimate-cli) | Command line for operators |
| 🟢 | [`multimate-plugin-sdk`](https://github.com/M-ultimate/multimate-plugin-sdk) | Build, sign and verify plugins |
| 🟢 | [`multimate-plugins-community`](https://github.com/M-ultimate/multimate-plugins-community) | Community plugins and examples |
| 🟢 | [`multimate-docs`](https://github.com/M-ultimate/multimate-docs) | Specification, decisions, diagrams |
| 🟢 | [`multimate-deployment`](https://github.com/M-ultimate/multimate-deployment) | Install, lab and end-to-end test |

## Responsible use

> [!WARNING]
> M-Ultimate Eye of God is a **governance and administration platform for infrastructure you own or are explicitly authorised to manage**. Discovery only targets declared ranges; every action is authenticated, approved and recorded in a hash-chained audit log. Using it against systems without authorisation is illegal and outside the scope of this project.

## Contributing

```text
[1] read CONTRIBUTING.md        [2] make check must pass
[3] sign the CLA (bot asks)    [4] vulnerabilities → SECURITY.md, never public issues
```

<div align="center"><sub><code>M-ULTIMATE // EYE OF GOD</code> · Apache-2.0 · <a href="https://github.com/M-ultimate">github.com/M-ultimate</a></sub></div>
