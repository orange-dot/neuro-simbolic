import Validation.SpecDSL
import Validation.Generated.AbsDiff
import Validation.Generated.AbsDiffStep

theorem AbsDiffStep_preserves_inv : preservesInv Validation.Generated.AbsDiff.AbsDiffSpec Validation.Generated.AbsDiffStep.AbsDiffStep := by
  intro s hs
  simp_all

theorem AbsDiffStep_respects_step : respectsStep Validation.Generated.AbsDiff.AbsDiffSpec Validation.Generated.AbsDiffStep.AbsDiffStep := by
  intro s hs
  simp_all [Candidate.transform]
  rfl

theorem AbsDiffStep_metric_nonincreasing : metricNonincreasing Validation.Generated.AbsDiff.AbsDiffSpec Validation.Generated.AbsDiffStep.AbsDiffStep := by
  intro s hs
  simp_all [Candidate.transform]
  omega
