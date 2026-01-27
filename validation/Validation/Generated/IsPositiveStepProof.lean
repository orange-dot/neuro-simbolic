import Validation.SpecDSL
import Validation.Generated.IsPositive
import Validation.Generated.IsPositiveStep

theorem IsPositiveStep_preserves_inv : preservesInv Validation.Generated.IsPositive.IsPositiveSpec Validation.Generated.IsPositiveStep.IsPositiveStep := by
  intro s hs
  simp_all

theorem IsPositiveStep_respects_step : respectsStep Validation.Generated.IsPositive.IsPositiveSpec Validation.Generated.IsPositiveStep.IsPositiveStep := by
  intro s hs
  simp_all [Candidate.transform]
  rfl

theorem IsPositiveStep_metric_nonincreasing : metricNonincreasing Validation.Generated.IsPositive.IsPositiveSpec Validation.Generated.IsPositiveStep.IsPositiveStep := by
  intro s hs
  simp_all [Candidate.transform]
  omega
