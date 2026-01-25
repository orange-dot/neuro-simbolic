import Validation.SpecDSL
import Validation.Generated.Arithmetic
import Validation.Generated.StepTowardGoal

namespace Generated

theorem StepTowardGoal_preserves_inv : preservesInv ArithmeticSpec StepTowardGoal := by
  intro s hs
  simp_all

theorem StepTowardGoal_respects_step : respectsStep ArithmeticSpec StepTowardGoal := by
  intro s hs
  simp_all [Candidate.transform]
  rfl

theorem StepTowardGoal_metric_nonincreasing : metricNonincreasing ArithmeticSpec StepTowardGoal := by
  intro s hs
  simp_all [Candidate.transform]
  omega

end Generated
