import Validation.SpecDSL
import Validation.Generated.Countdown
import Validation.Generated.CountdownStep

theorem CountdownStep_preserves_inv : preservesInv Validation.Generated.Countdown.CountdownSpec Validation.Generated.CountdownStep.CountdownStep := by
  intro s hs
  simp_all

theorem CountdownStep_respects_step : respectsStep Validation.Generated.Countdown.CountdownSpec Validation.Generated.CountdownStep.CountdownStep := by
  intro s hs
  simp_all [Candidate.transform]
  rfl

theorem CountdownStep_metric_nonincreasing : metricNonincreasing Validation.Generated.Countdown.CountdownSpec Validation.Generated.CountdownStep.CountdownStep := by
  intro s hs
  simp_all [Candidate.transform]
  omega
