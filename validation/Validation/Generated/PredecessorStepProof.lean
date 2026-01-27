import Validation.SpecDSL
import Validation.Generated.Predecessor
import Validation.Generated.PredecessorStep

theorem PredecessorStep_preserves_inv : preservesInv Validation.Generated.Predecessor.PredecessorSpec Validation.Generated.PredecessorStep.PredecessorStep := by
  intro s hs
  simp_all

theorem PredecessorStep_respects_step : respectsStep Validation.Generated.Predecessor.PredecessorSpec Validation.Generated.PredecessorStep.PredecessorStep := by
  intro s hs
  simp_all [Candidate.transform]
  rfl

theorem PredecessorStep_metric_nonincreasing : metricNonincreasing Validation.Generated.Predecessor.PredecessorSpec Validation.Generated.PredecessorStep.PredecessorStep := by
  intro s hs
  simp_all [Candidate.transform]
  omega
