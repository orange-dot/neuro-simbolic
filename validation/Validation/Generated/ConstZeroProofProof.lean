import Validation.SpecDSL
import Validation.Generated.ConstZero
import Validation.Generated.ConstZeroCandidate

theorem ConstZeroProof_preserves_inv : preservesInv Validation.Generated.ConstZero.ConstZeroSpec Validation.Generated.ConstZeroCandidate.ConstZeroCandidate := by
  intro s hs
  simp_all

theorem ConstZeroProof_respects_step : respectsStep Validation.Generated.ConstZero.ConstZeroSpec Validation.Generated.ConstZeroCandidate.ConstZeroCandidate := by
  intro s hs
  simp_all [Candidate.transform]
  rfl

theorem ConstZeroProof_metric_nonincreasing : metricNonincreasing Validation.Generated.ConstZero.ConstZeroSpec Validation.Generated.ConstZeroCandidate.ConstZeroCandidate := by
  intro s hs
  simp_all [Candidate.transform]
  omega
