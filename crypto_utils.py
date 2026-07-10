# Flagged as Medium: PQC Upgrade Required (RSA)
from cryptography.hazmat.primitives.asymmetric import rsa
from Crypto.Cipher import DES

def init_legacy_cipher(key):
    # Flagged as Critical: Weak Algorithm
    return DES.new(key, DES.MODE_ECB)

def make_key():
    return rsa.generate_private_key(
        public_exponent=65537,
        key_size=2048
    )
