import Validation.SpecDSL
import Validation.Generated.ConstZero
import Validation.Generated.ConstZeroStep

theorem ConstZeroStep_preserves_inv : preservesInv Validation.Generated.ConstZero.ConstZeroSpec Validation.Generated.ConstZeroStep.ConstZeroStep := by
  intro s hs
  simp_all

theorem ConstZeroStep_respects_step : respectsStep Validation.Generated.ConstZero.ConstZeroSpec Validation.Generated.ConstZeroStep.ConstZeroStep := by
  intro s hs
  simp_all [Candidate.transform]
  rfl

theorem ConstZeroStep_metric_nonincreasing : metricNonincreasing Validation.Generated.ConstZero.ConstZeroSpec Validation.Generated.ConstZeroStep.ConstZeroStep := by
  intro s hs
  simp_all [Candidate.transform]
  omega
