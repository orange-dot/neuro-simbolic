import Validation.SpecDSL
import Validation.Generated.Increment
import Validation.Generated.IncrementCandidate

theorem IncrementProof_preserves_inv : preservesInv Validation.Generated.Increment.IncrementSpec Validation.Generated.IncrementCandidate.IncrementCandidate := by
  intro s hs
  simp_all

theorem IncrementProof_respects_step : respectsStep Validation.Generated.Increment.IncrementSpec Validation.Generated.IncrementCandidate.IncrementCandidate := by
  intro s hs
  simp_all [Candidate.transform]
  rfl

theorem IncrementProof_metric_nonincreasing : metricNonincreasing Validation.Generated.Increment.IncrementSpec Validation.Generated.IncrementCandidate.IncrementCandidate := by
  intro s hs
  simp_all [Candidate.transform]
  omega
