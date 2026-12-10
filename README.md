# CipherMap Post-Quantum Cryptography Audit Sandbox (`v1.0.7`)

[![CipherMap Zero-Egress PQC Discovery & SARIF Upload](https://github.com/Ciphermap-io/vulnerable-pqc-sandbox/actions/workflows/ciphermap-pqc-scan.yml/badge.svg)](https://github.com/Ciphermap-io/vulnerable-pqc-sandbox/actions/workflows/ciphermap-pqc-scan.yml)
[![Public Repo PQC Scorecard](https://www.ciphermap.io/scan/badge/github/Ciphermap-io/vulnerable-pqc-sandbox)](https://www.ciphermap.io/scan/github/Ciphermap-io/vulnerable-pqc-sandbox)

Welcome to the official **CipherMap** evaluation sandbox (`v1.0.7`). This synthetic multi-language repository contains intentional classical and post-quantum cryptography vulnerabilities across **Go**, **JavaScript/Node.js**, and **Python** so security and platform engineering teams can verify **NSA CNSA 2.0**, **NIST FIPS 203/204/205**, **CycloneDX 1.7 (ECMA-424) CBOM**, and **GitHub Code Scanning SARIF 2.1.0** workflows with **zero source-code egress**.

---

## Quick Start (`CipherMap v1.0.7`)

### 1. Download the Signed Native CLI (or Run Keyless in GitHub Actions)
- **Local Workstation (`macOS` Apple Notarized / `Windows` Microsoft Authenticode / `Linux`):** Download the offline evaluation bundle at **[ciphermap.io/eval-pack](https://www.ciphermap.io/eval-pack)**.
- **Zero-Install Browser Scorecard:** Inspect this repository's live PQC readiness scorecard at **[ciphermap.io/scan/github/Ciphermap-io/vulnerable-pqc-sandbox](https://www.ciphermap.io/scan/github/Ciphermap-io/vulnerable-pqc-sandbox)**.
- **Keyless GitHub Actions (`0` Secrets):** Inspect [`.github/workflows/ciphermap-pqc-scan.yml`](.github/workflows/ciphermap-pqc-scan.yml) using `Ciphermap-io/ciphermap-action@v1` with GitHub OIDC (`id-token: write`).

### 2. Run Offline Multi-Language PQC Discovery (Free)
```bash
ciphermap preflight . --offline --no-telemetry
ciphermap scan . --offline --no-telemetry
ciphermap scan . --format sarif -o ciphermap.sarif --offline --no-telemetry
```

### 3. Preview Deterministic Remediation & Interactive Paid-Feature Sandbox (Free)
```bash
ciphermap fix . --dry-run --offline --no-telemetry
ciphermap demo
```

### 4. Export Signed CycloneDX 1.7 CBOM, Interactive HTML Explorer & 17-Mandate Crosswalk (7-Day Pro Trial / Tier A+)
After activating a 7-day corporate trial or commercial license (`ciphermap auth "<YOUR_KEY>"`):
```bash
ciphermap scan . --target cnsa-2.0 --offline --no-telemetry
ciphermap cbom . --spec-version 1.7 --include-archives --html cbom-explorer.html -o cbom-1.7.cdx.json --offline --no-telemetry
ciphermap report . --framework crosswalk -o readiness-crosswalk.json --offline --no-telemetry
```

---

## Intentional Cryptographic Findings Included

1. **Multi-Tree Stateful Hash Signatures (`XMSS^MT` — `main.go`):** CNSA 2.0 permits single-tree stateful LMS/XMSS firmware verification under strict state controls while flagging general-purpose multi-tree misuse.
2. **Weak Non-Cryptographic PRNG Seeding (`math/rand` — `main.go`):** Seeding cryptographic material from non-CSPRNG `math/rand` violates NIST SP 800-90A.
3. **Deprecated Classical Asymmetric & Legacy Hash Primitives (`server.js`, `crypto_utils.py`):** RSA-2048 (`<= 2048`-bit modulus sunset) and classical primitives vulnerable to Shor's algorithm under CNSA 2.0 / NIST IR 8547.
4. **Continuous Cryptographic Drift Baseline (`.ciphermap.lock`):** Demonstrates CI regression gating (`ciphermap report . --baseline ...`).

---

## Next Steps

- **Download Signed Offline CLI & Claim 7-Day Corporate Trial:** [https://www.ciphermap.io/eval-pack](https://www.ciphermap.io/eval-pack)
- **GitHub Marketplace Action (`Ciphermap-io/ciphermap-action`):** [https://github.com/marketplace/actions/ciphermap-pqc-cbom-scan](https://github.com/marketplace/actions/ciphermap-pqc-cbom-scan)
- **Local 11-Tool MCP Server (`Ciphermap-io/ciphermap-mcp`):** [https://github.com/Ciphermap-io/ciphermap-mcp](https://github.com/Ciphermap-io/ciphermap-mcp)
- **Enterprise Licensing & Pricing:** [https://www.ciphermap.io/pricing](https://www.ciphermap.io/pricing)
- **Offline PQC Code Scanner & Architecture Matrix:** [https://www.ciphermap.io/pqc-code-scanner](https://www.ciphermap.io/pqc-code-scanner)
- **2027 100-Day TLS & PQC Benchmark (5,818 Domains):** [https://www.ciphermap.io/benchmarks](https://www.ciphermap.io/benchmarks)
- **Offline In-Browser CycloneDX 1.7 CBOM Verifier:** [https://www.ciphermap.io/verify](https://www.ciphermap.io/verify)

---

*Maintained by **Ciphermap Technologies LLC** ([www.ciphermap.io](https://www.ciphermap.io), United States) — independent and unaffiliated with unrelated third-party domains.*
