import Validation.SpecDSL
import Validation.Generated.ModThree
import Validation.Generated.ModThreeStep

theorem ModThreeStep_preserves_inv : preservesInv Validation.Generated.ModThree.ModThreeSpec Validation.Generated.ModThreeStep.ModThreeStep := by
  intro s hs
  simp_all

theorem ModThreeStep_respects_step : respectsStep Validation.Generated.ModThree.ModThreeSpec Validation.Generated.ModThreeStep.ModThreeStep := by
  intro s hs
  simp_all [Candidate.transform]
  rfl

theorem ModThreeStep_metric_nonincreasing : metricNonincreasing Validation.Generated.ModThree.ModThreeSpec Validation.Generated.ModThreeStep.ModThreeStep := by
  intro s hs
  simp_all [Candidate.transform]
  omega
