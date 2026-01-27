import Validation.SpecDSL
import Validation.Generated.MinTwo
import Validation.Generated.MinTwoStep

theorem MinTwoStep_preserves_inv : preservesInv Validation.Generated.MinTwo.MinTwoSpec Validation.Generated.MinTwoStep.MinTwoStep := by
  intro s hs
  simp_all

theorem MinTwoStep_respects_step : respectsStep Validation.Generated.MinTwo.MinTwoSpec Validation.Generated.MinTwoStep.MinTwoStep := by
  intro s hs
  simp_all [Candidate.transform]
  rfl

theorem MinTwoStep_metric_nonincreasing : metricNonincreasing Validation.Generated.MinTwo.MinTwoSpec Validation.Generated.MinTwoStep.MinTwoStep := by
  intro s hs
  simp_all [Candidate.transform]
  omega
