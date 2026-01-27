import Validation.SpecDSL
import Validation.Generated.Countdown
import Validation.Generated.CountdownCandidate

theorem CountdownProof_preserves_inv : preservesInv Validation.Generated.Countdown.CountdownSpec Validation.Generated.CountdownCandidate.CountdownCandidate := by
  intro s hs
  simp_all

theorem CountdownProof_respects_step : respectsStep Validation.Generated.Countdown.CountdownSpec Validation.Generated.CountdownCandidate.CountdownCandidate := by
  intro s hs
  simp_all [Candidate.transform]
  rfl

theorem CountdownProof_metric_nonincreasing : metricNonincreasing Validation.Generated.Countdown.CountdownSpec Validation.Generated.CountdownCandidate.CountdownCandidate := by
  intro s hs
  simp_all [Candidate.transform]
  omega
