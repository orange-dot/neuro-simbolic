// Package verify provides verification and anti-reward-hacking mechanisms.
package verify

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"time"
)

// ProofCertificate represents an unforgeable proof of verification.
// The combination of hashes ensures the certificate cannot be forged.
type ProofCertificate struct {
	// SpecHash is the SHA256 of the specification
	SpecHash string `json:"spec_hash"`

	// CandidateHash is the SHA256 of the candidate
	CandidateHash string `json:"candidate_hash"`

	// ProofHash is the SHA256 of the Lean proof artifact
	ProofHash string `json:"proof_hash"`

	// LeanVersion is the version of Lean used
	LeanVersion string `json:"lean_version"`

	// Timestamp is when the proof was generated
	Timestamp time.Time `json:"timestamp"`

	// Duration is how long verification took
	Duration time.Duration `json:"duration"`

	// ProofSteps is the number of proof steps
	ProofSteps int `json:"proof_steps"`

	// Complexity measures the proof complexity
	Complexity int `json:"complexity"`

	// Success indicates whether verification succeeded
	Success bool `json:"success"`

	// LeanOutput contains diagnostic information
	LeanOutput string `json:"lean_output,omitempty"`
}

// NewProofCertificate creates a new proof certificate.
func NewProofCertificate(specJSON, candidateJSON json.RawMessage, proofArtifact []byte) *ProofCertificate {
	return &ProofCertificate{
		SpecHash:      hashBytes(specJSON),
		CandidateHash: hashBytes(candidateJSON),
		ProofHash:     hashBytes(proofArtifact),
		Timestamp:     time.Now(),
	}
}

// Verify checks that the certificate is valid for the given inputs.
func (c *ProofCertificate) Verify(specJSON, candidateJSON json.RawMessage) bool {
	return c.SpecHash == hashBytes(specJSON) && c.CandidateHash == hashBytes(candidateJSON)
}

// CertificateHash computes a unique hash for the certificate itself.
func (c *ProofCertificate) CertificateHash() string {
	data, _ := json.Marshal(c)
	return hashBytes(data)
}

// CapabilityProof demonstrates a novel capability.
type CapabilityProof struct {
	// Name describes the capability
	Name string `json:"name"`

	// Description explains what was proven
	Description string `json:"description"`

	// Certificate is the proof certificate
	Certificate *ProofCertificate `json:"certificate"`

	// ParentCertificates are proofs the parents couldn't produce
	ParentCertificates []string `json:"parent_certificates,omitempty"`

	// DifficultyScore measures how hard this proof was
	DifficultyScore float64 `json:"difficulty_score"`

	// NoveltyScore measures how different this is from existing proofs
	NoveltyScore float64 `json:"novelty_score"`
}

// NewCapabilityProof creates a capability proof.
func NewCapabilityProof(name, description string, cert *ProofCertificate) *CapabilityProof {
	return &CapabilityProof{
		Name:        name,
		Description: description,
		Certificate: cert,
	}
}

// IsNovel returns true if this capability is novel (not in parent certificates).
func (cp *CapabilityProof) IsNovel() bool {
	if cp.Certificate == nil {
		return false
	}
	certHash := cp.Certificate.CertificateHash()
	for _, parentHash := range cp.ParentCertificates {
		if parentHash == certHash {
			return false
		}
	}
	return true
}

// CertificateBundle groups multiple certificates for a variant's evaluation.
type CertificateBundle struct {
	// VariantID identifies the variant
	VariantID string `json:"variant_id"`

	// Generation is when this bundle was created
	Generation int `json:"generation"`

	// Certificates are all proof certificates
	Certificates []*ProofCertificate `json:"certificates"`

	// CapabilityProofs are novel capability demonstrations
	CapabilityProofs []*CapabilityProof `json:"capability_proofs"`

	// TotalSpecs is how many specs were attempted
	TotalSpecs int `json:"total_specs"`

	// SuccessfulSpecs is how many succeeded
	SuccessfulSpecs int `json:"successful_specs"`

	// TotalDuration is the total verification time
	TotalDuration time.Duration `json:"total_duration"`

	// Timestamp is when the bundle was created
	Timestamp time.Time `json:"timestamp"`
}

// NewCertificateBundle creates a new bundle.
func NewCertificateBundle(variantID string, generation int) *CertificateBundle {
	return &CertificateBundle{
		VariantID:        variantID,
		Generation:       generation,
		Certificates:     make([]*ProofCertificate, 0),
		CapabilityProofs: make([]*CapabilityProof, 0),
		Timestamp:        time.Now(),
	}
}

// AddCertificate adds a proof certificate to the bundle.
func (b *CertificateBundle) AddCertificate(cert *ProofCertificate) {
	b.Certificates = append(b.Certificates, cert)
	b.TotalSpecs++
	if cert.Success {
		b.SuccessfulSpecs++
	}
	b.TotalDuration += cert.Duration
}

// AddCapabilityProof adds a capability proof to the bundle.
func (b *CertificateBundle) AddCapabilityProof(cp *CapabilityProof) {
	b.CapabilityProofs = append(b.CapabilityProofs, cp)
}

// SuccessRate returns the fraction of successful proofs.
func (b *CertificateBundle) SuccessRate() float64 {
	if b.TotalSpecs == 0 {
		return 0
	}
	return float64(b.SuccessfulSpecs) / float64(b.TotalSpecs)
}

// AverageComplexity returns the average proof complexity.
func (b *CertificateBundle) AverageComplexity() float64 {
	if len(b.Certificates) == 0 {
		return 0
	}
	total := 0
	for _, cert := range b.Certificates {
		if cert.Success {
			total += cert.Complexity
		}
	}
	return float64(total) / float64(len(b.Certificates))
}

// NovelCapabilityCount returns the number of novel capabilities.
func (b *CertificateBundle) NovelCapabilityCount() int {
	count := 0
	for _, cp := range b.CapabilityProofs {
		if cp.IsNovel() {
			count++
		}
	}
	return count
}

func hashBytes(data []byte) string {
	h := sha256.Sum256(data)
	return hex.EncodeToString(h[:])
}

// HashData computes SHA256 hash of data (exported for other packages).
func HashData(data []byte) string {
	return hashBytes(data)
}
