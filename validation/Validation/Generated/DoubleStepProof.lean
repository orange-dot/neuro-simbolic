import Validation.SpecDSL
import Validation.Generated.Double
import Validation.Generated.DoubleStep

theorem DoubleStep_preserves_inv : preservesInv Validation.Generated.Double.DoubleSpec Validation.Generated.DoubleStep.DoubleStep := by
  intro s hs
  simp_all

theorem DoubleStep_respects_step : respectsStep Validation.Generated.Double.DoubleSpec Validation.Generated.DoubleStep.DoubleStep := by
  intro s hs
  simp_all [Candidate.transform]
  rfl

theorem DoubleStep_metric_nonincreasing : metricNonincreasing Validation.Generated.Double.DoubleSpec Validation.Generated.DoubleStep.DoubleStep := by
  intro s hs
  simp_all [Candidate.transform]
  omega
