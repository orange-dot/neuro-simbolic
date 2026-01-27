import Validation.SpecDSL
import Validation.Generated.Halve
import Validation.Generated.HalveCandidate

theorem HalveProof_preserves_inv : preservesInv Validation.Generated.Halve.HalveSpec Validation.Generated.HalveCandidate.HalveCandidate := by
  intro s hs
  simp_all

theorem HalveProof_respects_step : respectsStep Validation.Generated.Halve.HalveSpec Validation.Generated.HalveCandidate.HalveCandidate := by
  intro s hs
  simp_all [Candidate.transform]
  rfl

theorem HalveProof_metric_nonincreasing : metricNonincreasing Validation.Generated.Halve.HalveSpec Validation.Generated.HalveCandidate.HalveCandidate := by
  intro s hs
  simp_all [Candidate.transform]
  omega
