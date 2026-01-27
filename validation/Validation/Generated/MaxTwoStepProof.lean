import Validation.SpecDSL
import Validation.Generated.MaxTwo
import Validation.Generated.MaxTwoStep

theorem MaxTwoStep_preserves_inv : preservesInv Validation.Generated.MaxTwo.MaxTwoSpec Validation.Generated.MaxTwoStep.MaxTwoStep := by
  intro s hs
  simp_all

theorem MaxTwoStep_respects_step : respectsStep Validation.Generated.MaxTwo.MaxTwoSpec Validation.Generated.MaxTwoStep.MaxTwoStep := by
  intro s hs
  simp_all [Candidate.transform]
  rfl

theorem MaxTwoStep_metric_nonincreasing : metricNonincreasing Validation.Generated.MaxTwo.MaxTwoSpec Validation.Generated.MaxTwoStep.MaxTwoStep := by
  intro s hs
  simp_all [Candidate.transform]
  omega
