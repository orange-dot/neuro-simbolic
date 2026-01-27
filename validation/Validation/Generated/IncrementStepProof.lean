import Validation.SpecDSL
import Validation.Generated.Increment
import Validation.Generated.IncrementStep

theorem IncrementStep_preserves_inv : preservesInv Validation.Generated.Increment.IncrementSpec Validation.Generated.IncrementStep.IncrementStep := by
  intro s hs
  simp_all

theorem IncrementStep_respects_step : respectsStep Validation.Generated.Increment.IncrementSpec Validation.Generated.IncrementStep.IncrementStep := by
  intro s hs
  simp_all [Candidate.transform]
  rfl

theorem IncrementStep_metric_nonincreasing : metricNonincreasing Validation.Generated.Increment.IncrementSpec Validation.Generated.IncrementStep.IncrementStep := by
  intro s hs
  simp_all [Candidate.transform]
  omega
