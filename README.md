# 🧪 CipherMap Post-Quantum Cryptography Audit Sandbox

Welcome to the official **CipherMap** evaluation sandbox. This repository contains deliberate cryptographic vulnerabilities designed to teach you how to audit and remediate software systems for **CNSA 2.0 (Commercial National Security Algorithm Suite)** and **FIPS 140-3** compliance.

Normally, advanced auditing features (compliance targets, automated hybrid patching, and PDF generation) require a commercial **Auditor** or **Enterprise** license key. However, this repository is whitelisted to allow **free, offline evaluation of all premium features**.

---

## ⚡ Quick Start

### 1. Download & Install the CLI
Download and install the CipherMap CLI on your local development machine:
```bash
curl -sSf https://www.ciphermap.io/install.sh | sh
```

### 2. Run a Compliance Scan
Scan this directory using the strict **CNSA 2.0** compliance target. The scanner will trace abstract syntax tree (AST) dependencies in Go, JavaScript/TypeScript, and Python:
```bash
# If installed to PATH:
ciphermap scan . --target=cnsa-2.0

# If installed to current folder:
./ciphermap scan . --target=cnsa-2.0
```

### 3. Generate a Combined Hybrid Patch
Generate post-quantum secure hybrid patches (nesting classical ECDH parameters inside lattice-based ML-KEM encapsulation keys) automatically:
```bash
# If installed to PATH:
ciphermap scan . --patch-hybrid

# If installed to current folder:
./ciphermap scan . --patch-hybrid
```

### 4. Export an Audit Readiness Report
Export an unmodifiable, CISO-ready PDF/HTML compliance assessment report detailing your migration milestones:
```bash
# If installed to PATH:
ciphermap scan . --pdf-report=readiness.html

# If installed to current folder:
./ciphermap scan . --pdf-report=readiness.html
```
*To view the report, double-click the generated `readiness.html` file to open it in any web browser.*

### 5. Export JSON Reports
Export findings in structured JSON format to integrate with CI/CD tools or custom pipelines:
```bash
# If installed to PATH:
ciphermap scan . --format json --output report.json

# If installed to current folder:
./ciphermap scan . --format json --output report.json
```
*To view the JSON content, run `cat report.json` in your terminal or open it in your code editor.*

---

## 📚 What You Will Learn (Vulnerabilities Included)

This sandbox demonstrates five critical compliance checks implemented by the scanning engine:

1. **Stateful Hash-Based Signatures (LMS/XMSS)**
   * *Where:* `main.go`
   * *Rule:* CNSA 2.0 permits single-tree signatures (LMS/XMSS) but strictly **excludes multi-tree variants (XMSS^MT)** for general software updates. The scanner flags `XMSS-MT_SHA2-10d_256`.
2. **SHA-3 & SLH-DSA Exclusions**
   * *Where:* `server.js`
   * *Rule:* While standardized by NIST, CNSA 2.0 excludes SHA-3 and SLH-DSA for software update signing. The linter flags imports of `sha3` and `slh-dsa-wasm`.
3. **Weak Entropy Seeding (NIST SP 800-90A)**
   * *Where:* `main.go`
   * *Rule:* Cryptographic key seeds must be sourced from secure DRBG sources. Seeding key generators via `math/rand` and timestamps triggers a CRITICAL audit block.
4. **FIPS 140-2 Historical Sunset**
   * *Where:* `server.js` and `crypto_utils.py`
   * *Rule:* All legacy FIPS 140-2 cryptographic module validations sunset in **September 2026**. Modulus sizes <= 2048-bit RSA keys are flagged.
5. **Drift Detection Gating**
   * *Where:* `.ciphermap.lock`
   * *Rule:* The scanner enforces strict cryptographic drift checks in CI/CD. If new cryptographic vulnerabilities are introduced, the build exits non-zero.

---

## 🔒 Security & Anti-Manipulation Boundaries

To prevent licensing system bypasses on proprietary codebases, the local sandbox trial bypass checks:
1. **Repository Name:** The folder base name must be `vulnerable-sandbox`, `vulnerable-pqc-sandbox`, or `demo-workspace`.
2. **File Count:** The folder must contain **fewer than 15 source code files**.
3. **Repository Origin:** The local `.git/config` remote origin URL must point to `github.com/Ciphermap-io/vulnerable-pqc-sandbox`.
4. **Integrity Lock:** The configuration parameters inside `package.json`, `requirements.txt`, `go.mod`, and `crypto_utils.py` must match their exact unmodified signatures and file sizes.

Altering configuration templates or importing foreign project modules will automatically lock the premium capabilities.

---

## 🚀 Going to Production

To scan your company's private codebases, audit developer seats, and enforce compliance gating, purchase a license key:

👉 **[Upgrade & Get License Key](https://www.ciphermap.io/pricing)**
