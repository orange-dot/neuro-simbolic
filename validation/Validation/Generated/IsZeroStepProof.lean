import Validation.SpecDSL
import Validation.Generated.IsZero
import Validation.Generated.IsZeroStep

theorem IsZeroStep_preserves_inv : preservesInv Validation.Generated.IsZero.IsZeroSpec Validation.Generated.IsZeroStep.IsZeroStep := by
  intro s hs
  simp_all

theorem IsZeroStep_respects_step : respectsStep Validation.Generated.IsZero.IsZeroSpec Validation.Generated.IsZeroStep.IsZeroStep := by
  intro s hs
  simp_all [Candidate.transform]
  rfl

theorem IsZeroStep_metric_nonincreasing : metricNonincreasing Validation.Generated.IsZero.IsZeroSpec Validation.Generated.IsZeroStep.IsZeroStep := by
  intro s hs
  simp_all [Candidate.transform]
  omega
