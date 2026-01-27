import Validation.SpecDSL
import Validation.Generated.Arithmetic
import Validation.Generated.StepTowardGoal

theorem StepTowardGoal_preserves_inv : preservesInv Validation.Generated.Arithmetic.ArithmeticSpec Validation.Generated.StepTowardGoal.StepTowardGoal := by
  intro s hs
  simp_all

theorem StepTowardGoal_respects_step : respectsStep Validation.Generated.Arithmetic.ArithmeticSpec Validation.Generated.StepTowardGoal.StepTowardGoal := by
  intro s hs
  simp_all [Candidate.transform]
  rfl

theorem StepTowardGoal_metric_nonincreasing : metricNonincreasing Validation.Generated.Arithmetic.ArithmeticSpec Validation.Generated.StepTowardGoal.StepTowardGoal := by
  intro s hs
  simp_all [Candidate.transform]
  omega
