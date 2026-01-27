import Validation.SpecDSL
import Validation.Generated.Identity
import Validation.Generated.IdentityCandidate

theorem IdentityProof_preserves_inv : preservesInv Validation.Generated.Identity.IdentitySpec Validation.Generated.IdentityCandidate.IdentityCandidate := by
  intro s hs
  simp_all

theorem IdentityProof_respects_step : respectsStep Validation.Generated.Identity.IdentitySpec Validation.Generated.IdentityCandidate.IdentityCandidate := by
  intro s hs
  simp_all [Candidate.transform]
  rfl

theorem IdentityProof_metric_nonincreasing : metricNonincreasing Validation.Generated.Identity.IdentitySpec Validation.Generated.IdentityCandidate.IdentityCandidate := by
  intro s hs
  simp_all [Candidate.transform]
  omega
