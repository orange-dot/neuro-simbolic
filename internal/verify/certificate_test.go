package verify

import (
	"encoding/json"
	"testing"
	"time"
)

func TestNewProofCertificate(t *testing.T) {
	spec := json.RawMessage(`{"name":"test_spec"}`)
	candidate := json.RawMessage(`{"transform":"identity"}`)
	proof := []byte("proof artifact content")

	cert := NewProofCertificate(spec, candidate, proof)

	if cert.SpecHash == "" {
		t.Error("SpecHash should not be empty")
	}
	if cert.CandidateHash == "" {
		t.Error("CandidateHash should not be empty")
	}
	if cert.ProofHash == "" {
		t.Error("ProofHash should not be empty")
	}
	if cert.Timestamp.IsZero() {
		t.Error("Timestamp should be set")
	}
}

func TestProofCertificateVerify(t *testing.T) {
	spec := json.RawMessage(`{"name":"test_spec"}`)
	candidate := json.RawMessage(`{"transform":"identity"}`)
	proof := []byte("proof artifact content")

	cert := NewProofCertificate(spec, candidate, proof)

	// Should verify with same inputs
	if !cert.Verify(spec, candidate) {
		t.Error("Certificate should verify with original inputs")
	}

	// Should fail with different spec
	differentSpec := json.RawMessage(`{"name":"different"}`)
	if cert.Verify(differentSpec, candidate) {
		t.Error("Certificate should not verify with different spec")
	}

	// Should fail with different candidate
	differentCandidate := json.RawMessage(`{"transform":"different"}`)
	if cert.Verify(spec, differentCandidate) {
		t.Error("Certificate should not verify with different candidate")
	}
}

func TestCertificateHash(t *testing.T) {
	spec := json.RawMessage(`{"name":"test"}`)
	candidate := json.RawMessage(`{"x":1}`)
	proof := []byte("proof")

	cert := NewProofCertificate(spec, candidate, proof)
	cert.Success = true
	cert.LeanVersion = "4.0.0"

	hash1 := cert.CertificateHash()
	if hash1 == "" {
		t.Error("CertificateHash should not be empty")
	}

	// Same certificate should produce same hash
	hash2 := cert.CertificateHash()
	if hash1 != hash2 {
		t.Error("Same certificate should produce same hash")
	}

	// Different certificate should produce different hash
	cert2 := NewProofCertificate(spec, candidate, proof)
	cert2.Success = false
	hash3 := cert2.CertificateHash()
	if hash1 == hash3 {
		t.Error("Different certificates should produce different hashes")
	}
}

func TestCapabilityProof(t *testing.T) {
	cert := &ProofCertificate{
		SpecHash:      "abc123",
		CandidateHash: "def456",
		ProofHash:     "ghi789",
		Success:       true,
	}

	cp := NewCapabilityProof("test_cap", "proves something", cert)

	if cp.Name != "test_cap" {
		t.Errorf("Name mismatch: got %s", cp.Name)
	}
	if cp.Certificate != cert {
		t.Error("Certificate should be set")
	}

	// Should be novel when no parent certificates
	if !cp.IsNovel() {
		t.Error("Should be novel when no parent certificates")
	}

	// Add parent certificate matching this one
	cp.ParentCertificates = []string{cert.CertificateHash()}
	if cp.IsNovel() {
		t.Error("Should not be novel when matching parent certificate exists")
	}

	// Nil certificate should not be novel
	cpNil := &CapabilityProof{Name: "nil_cert"}
	if cpNil.IsNovel() {
		t.Error("Nil certificate should not be considered novel")
	}
}

func TestCertificateBundle(t *testing.T) {
	bundle := NewCertificateBundle("variant1", 5)

	if bundle.VariantID != "variant1" {
		t.Errorf("VariantID mismatch: got %s", bundle.VariantID)
	}
	if bundle.Generation != 5 {
		t.Errorf("Generation mismatch: got %d", bundle.Generation)
	}
	if len(bundle.Certificates) != 0 {
		t.Error("Certificates should be empty initially")
	}

	// Add certificates
	cert1 := &ProofCertificate{
		Success:    true,
		Complexity: 50,
		Duration:   time.Second,
	}
	cert2 := &ProofCertificate{
		Success:    true,
		Complexity: 100,
		Duration:   2 * time.Second,
	}
	cert3 := &ProofCertificate{
		Success:    false,
		Complexity: 0,
	}

	bundle.AddCertificate(cert1)
	bundle.AddCertificate(cert2)
	bundle.AddCertificate(cert3)

	if bundle.TotalSpecs != 3 {
		t.Errorf("TotalSpecs should be 3, got %d", bundle.TotalSpecs)
	}
	if bundle.SuccessfulSpecs != 2 {
		t.Errorf("SuccessfulSpecs should be 2, got %d", bundle.SuccessfulSpecs)
	}

	// Test success rate
	rate := bundle.SuccessRate()
	expected := 2.0 / 3.0
	if rate < expected-0.01 || rate > expected+0.01 {
		t.Errorf("SuccessRate: expected ~%f, got %f", expected, rate)
	}

	// Test average complexity
	avgComp := bundle.AverageComplexity()
	expectedComp := (50.0 + 100.0 + 0.0) / 3.0
	if avgComp < expectedComp-1 || avgComp > expectedComp+1 {
		t.Errorf("AverageComplexity: expected ~%f, got %f", expectedComp, avgComp)
	}
}

func TestCertificateBundleNovelCapabilities(t *testing.T) {
	bundle := NewCertificateBundle("v1", 1)

	// Add some capability proofs
	novel1 := &CapabilityProof{
		Name: "cap1",
		Certificate: &ProofCertificate{
			SpecHash: "hash1",
			Success:  true,
		},
	}
	novel2 := &CapabilityProof{
		Name: "cap2",
		Certificate: &ProofCertificate{
			SpecHash: "hash2",
			Success:  true,
		},
	}
	notNovel := &CapabilityProof{
		Name:               "cap3",
		Certificate:        &ProofCertificate{SpecHash: "hash3", Success: true},
		ParentCertificates: []string{}, // Will make it novel, need to add matching parent
	}

	bundle.AddCapabilityProof(novel1)
	bundle.AddCapabilityProof(novel2)
	bundle.AddCapabilityProof(notNovel)

	// All three have certificates and no matching parents, so all novel
	count := bundle.NovelCapabilityCount()
	if count != 3 {
		t.Errorf("NovelCapabilityCount: expected 3, got %d", count)
	}

	// Make one not novel by adding matching parent certificate
	notNovel.ParentCertificates = []string{notNovel.Certificate.CertificateHash()}
	count = bundle.NovelCapabilityCount()
	if count != 2 {
		t.Errorf("NovelCapabilityCount after parent match: expected 2, got %d", count)
	}
}

func TestHashData(t *testing.T) {
	data1 := []byte("test data")
	data2 := []byte("test data")
	data3 := []byte("different data")

	hash1 := HashData(data1)
	hash2 := HashData(data2)
	hash3 := HashData(data3)

	if hash1 == "" {
		t.Error("Hash should not be empty")
	}
	if hash1 != hash2 {
		t.Error("Same data should produce same hash")
	}
	if hash1 == hash3 {
		t.Error("Different data should produce different hash")
	}

	// Hash should be hex encoded
	for _, c := range hash1 {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			t.Errorf("Hash should be hex encoded, got character: %c", c)
		}
	}
}
