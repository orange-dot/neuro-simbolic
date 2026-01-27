import Validation.SpecDSL
import Validation.Generated.Square
import Validation.Generated.SquareStep

theorem SquareStep_preserves_inv : preservesInv Validation.Generated.Square.SquareSpec Validation.Generated.SquareStep.SquareStep := by
  intro s hs
  simp_all

theorem SquareStep_respects_step : respectsStep Validation.Generated.Square.SquareSpec Validation.Generated.SquareStep.SquareStep := by
  intro s hs
  simp_all [Candidate.transform]
  rfl

theorem SquareStep_metric_nonincreasing : metricNonincreasing Validation.Generated.Square.SquareSpec Validation.Generated.SquareStep.SquareStep := by
  intro s hs
  simp_all [Candidate.transform]
  omega
