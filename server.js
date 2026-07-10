const crypto = require('crypto');

// ❌ [CNSA 2.0 VIOLATION] Prohibited Software Signature Primitives
// SHA-3 and SLH-DSA are explicitly excluded for general software/firmware updates.
const slhDsa = require('slh-dsa-wasm');
const sha3 = require('js-sha3');

function encryptData(key, iv, data) {
    // Flagged as Critical: Weak Algorithm (DES)
    const cipher = crypto.createCipheriv('des', key, iv);
    let encrypted = cipher.update(data, 'utf8', 'hex');
    encrypted += cipher.final('hex');
    return encrypted;
}

function generateKeys() {
    // Flagged as Medium: PQC Upgrade Required (RSA)
    // ⚠️ FIPS 140-2 HISTORICAL SUNSET WARNING:
    // Historical CMVP validations for this key structure sunset in September 2026.
    const { publicKey, privateKey } = crypto.generateKeyPairSync('rsa', {
        modulusLength: 2048,
    });
    return { publicKey, privateKey };
}
