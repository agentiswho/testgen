<h1 align="center">TestGen</h1>

<div align="center">

[![CI](https://github.com/agentiswho/testgen/actions/workflows/ci.yml/badge.svg)](https://github.com/agentiswho/testgen/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/agentiswho/testgen)](https://github.com/agentiswho/testgen/releases)
[![Go](https://img.shields.io/badge/Go-1.27%2B-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![MIT](https://img.shields.io/badge/License-MIT-blue)](LICENSE)

**Define the behavior. Scaffold the test. Implement with confidence.**

[English documentation](docs/en/README.md) · [مستندات فارسی](docs/fa/README.md)

</div>

## ✨ What is TestGen?

TestGen is a deterministic CLI that turns a test name and a behavioral description into a native, deliberately failing test scaffold. It gives coding agents a concrete handoff: one agent defines what to test, another implements the test assertions, and a developer implements the behavior.

TestGen does not choose scenarios, write assertions, or generate application code. It runs locally without AI or a network service.

Part of [AgentIsWho](https://github.com/agentiswho), an initiative to build better agents and the tools that help them work reliably together.

## 🌐 Supported programming languages

| Language | Test files | Status |
| --- | --- | --- |
| Go | `*_test.go` | Supported |

Want support for another language? See [Adding a language](docs/en/adding-a-language.md).

## 🚀 Getting started

### 1. Use with an AI agent

Choose the [English skill](docs/en/SKILL.MD) or [Persian skill](docs/fa/SKILL.MD). Save it as `SKILL.md` in your agent's supported skills directory (for example, `.agents/skills/testgen/SKILL.md`).

Ask your agent to use TestGen to scaffold tests from your requirements. The skill explains how to locate or install a verified binary, generate scaffolds, and hand them off without implementing assertions. See the [complete guide](docs/en/README.md).

### 2. Use the CLI directly

Download the binary for your OS and CPU from [GitHub Releases](https://github.com/agentiswho/testgen/releases), verify it against `checksums.txt` from the same release, and make it available as `testgen` (or `testgen.exe` on Windows).

```sh
testgen --test "Reject invalid password" --comment "Reject passwords shorter than 8 characters." --package auth internal/auth/password_test.go
```

This creates or appends a native Go test with a behavior description and a failing placeholder, not a finished test. See the [installation and CLI guide](docs/en/README.md) for all options and platform instructions.

## 🤝 Contributing

Issues, documentation improvements, fixes, and new language adapters are welcome. Read [CONTRIBUTING.md](CONTRIBUTING.md), [How it works](docs/en/how-it-works.md), and [Adding a language](docs/en/adding-a-language.md) before opening a pull request.

## 📜 License

[MIT License](LICENSE). The copyright notice in the current license still needs to be finalized by the repository owner.
