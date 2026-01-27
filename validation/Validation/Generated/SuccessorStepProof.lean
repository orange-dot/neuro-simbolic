import Validation.SpecDSL
import Validation.Generated.Successor
import Validation.Generated.SuccessorStep

theorem SuccessorStep_preserves_inv : preservesInv Validation.Generated.Successor.SuccessorSpec Validation.Generated.SuccessorStep.SuccessorStep := by
  intro s hs
  simp_all

theorem SuccessorStep_respects_step : respectsStep Validation.Generated.Successor.SuccessorSpec Validation.Generated.SuccessorStep.SuccessorStep := by
  intro s hs
  simp_all [Candidate.transform]
  rfl

theorem SuccessorStep_metric_nonincreasing : metricNonincreasing Validation.Generated.Successor.SuccessorSpec Validation.Generated.SuccessorStep.SuccessorStep := by
  intro s hs
  simp_all [Candidate.transform]
  omega
