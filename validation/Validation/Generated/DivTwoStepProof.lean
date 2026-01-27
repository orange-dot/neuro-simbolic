import Validation.SpecDSL
import Validation.Generated.DivTwo
import Validation.Generated.DivTwoStep

theorem DivTwoStep_preserves_inv : preservesInv Validation.Generated.DivTwo.DivTwoSpec Validation.Generated.DivTwoStep.DivTwoStep := by
  intro s hs
  simp_all

theorem DivTwoStep_respects_step : respectsStep Validation.Generated.DivTwo.DivTwoSpec Validation.Generated.DivTwoStep.DivTwoStep := by
  intro s hs
  simp_all [Candidate.transform]
  rfl

theorem DivTwoStep_metric_nonincreasing : metricNonincreasing Validation.Generated.DivTwo.DivTwoSpec Validation.Generated.DivTwoStep.DivTwoStep := by
  intro s hs
  simp_all [Candidate.transform]
  omega
