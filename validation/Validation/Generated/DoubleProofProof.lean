import Validation.SpecDSL
import Validation.Generated.Double
import Validation.Generated.DoubleCandidate

theorem DoubleProof_preserves_inv : preservesInv Validation.Generated.Double.DoubleSpec Validation.Generated.DoubleCandidate.DoubleCandidate := by
  intro s hs
  simp_all

theorem DoubleProof_respects_step : respectsStep Validation.Generated.Double.DoubleSpec Validation.Generated.DoubleCandidate.DoubleCandidate := by
  intro s hs
  simp_all [Candidate.transform]
  rfl

theorem DoubleProof_metric_nonincreasing : metricNonincreasing Validation.Generated.Double.DoubleSpec Validation.Generated.DoubleCandidate.DoubleCandidate := by
  intro s hs
  simp_all [Candidate.transform]
  omega
