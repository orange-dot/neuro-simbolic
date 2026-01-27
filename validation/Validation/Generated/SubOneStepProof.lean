import Validation.SpecDSL
import Validation.Generated.SubOne
import Validation.Generated.SubOneStep

theorem SubOneStep_preserves_inv : preservesInv Validation.Generated.SubOne.SubOneSpec Validation.Generated.SubOneStep.SubOneStep := by
  intro s hs
  simp_all

theorem SubOneStep_respects_step : respectsStep Validation.Generated.SubOne.SubOneSpec Validation.Generated.SubOneStep.SubOneStep := by
  intro s hs
  simp_all [Candidate.transform]
  rfl

theorem SubOneStep_metric_nonincreasing : metricNonincreasing Validation.Generated.SubOne.SubOneSpec Validation.Generated.SubOneStep.SubOneStep := by
  intro s hs
  simp_all [Candidate.transform]
  omega
