import Validation.SpecDSL
import Validation.Generated.Halve
import Validation.Generated.HalveStep

theorem HalveStep_preserves_inv : preservesInv Validation.Generated.Halve.HalveSpec Validation.Generated.HalveStep.HalveStep := by
  intro s hs
  simp_all

theorem HalveStep_respects_step : respectsStep Validation.Generated.Halve.HalveSpec Validation.Generated.HalveStep.HalveStep := by
  intro s hs
  simp_all [Candidate.transform]
  rfl

theorem HalveStep_metric_nonincreasing : metricNonincreasing Validation.Generated.Halve.HalveSpec Validation.Generated.HalveStep.HalveStep := by
  intro s hs
  simp_all [Candidate.transform]
  omega
