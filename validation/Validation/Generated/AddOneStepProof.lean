import Validation.SpecDSL
import Validation.Generated.AddOne
import Validation.Generated.AddOneStep

theorem AddOneStep_preserves_inv : preservesInv Validation.Generated.AddOne.AddOneSpec Validation.Generated.AddOneStep.AddOneStep := by
  intro s hs
  simp_all

theorem AddOneStep_respects_step : respectsStep Validation.Generated.AddOne.AddOneSpec Validation.Generated.AddOneStep.AddOneStep := by
  intro s hs
  simp_all [Candidate.transform]
  rfl

theorem AddOneStep_metric_nonincreasing : metricNonincreasing Validation.Generated.AddOne.AddOneSpec Validation.Generated.AddOneStep.AddOneStep := by
  intro s hs
  simp_all [Candidate.transform]
  omega
