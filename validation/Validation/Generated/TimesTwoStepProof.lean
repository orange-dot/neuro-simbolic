import Validation.SpecDSL
import Validation.Generated.TimesTwo
import Validation.Generated.TimesTwoStep

theorem TimesTwoStep_preserves_inv : preservesInv Validation.Generated.TimesTwo.TimesTwoSpec Validation.Generated.TimesTwoStep.TimesTwoStep := by
  intro s hs
  simp_all

theorem TimesTwoStep_respects_step : respectsStep Validation.Generated.TimesTwo.TimesTwoSpec Validation.Generated.TimesTwoStep.TimesTwoStep := by
  intro s hs
  simp_all [Candidate.transform]
  rfl

theorem TimesTwoStep_metric_nonincreasing : metricNonincreasing Validation.Generated.TimesTwo.TimesTwoSpec Validation.Generated.TimesTwoStep.TimesTwoStep := by
  intro s hs
  simp_all [Candidate.transform]
  omega
