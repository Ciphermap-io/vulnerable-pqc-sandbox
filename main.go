package main

import (
	"crypto/md5"  // Flagged as Critical: Weak Algorithm
	"crypto/rsa"  // Flagged as Medium: PQC Upgrade Required (RSA)
	"fmt"
	"math/rand"   // Flagged as Critical: Weak DRBG Source
	"time"
)

func main() {
	h := md5.New()
	h.Write([]byte("hello"))
	fmt.Printf("Hash: %x\n", h.Sum(nil))

	// ❌ [CNSA 2.0 VIOLATION] Stateful Hash-Based Signature XMSS^MT (multi-tree variant)
	// Excluded from approved Commercial National Security Algorithm Suite 2.0 standards.
	xmssSignatureScheme := "XMSS-MT_SHA2-10d_256"
	fmt.Printf("Scheme: %s\n", xmssSignatureScheme)

	// ❌ [NIST SP 800-90A VIOLATION] Weak Entropy Seeding
	// Key-generation seeds must be derived from cryptographically secure DRBGs, not math/rand time seeds.
	rand.Seed(time.Now().UnixNano())
	fmt.Printf("Weak Seed: %d\n", rand.Intn(100))
}
