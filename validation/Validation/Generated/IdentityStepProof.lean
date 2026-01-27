import Validation.SpecDSL
import Validation.Generated.Identity
import Validation.Generated.IdentityStep

theorem IdentityStep_preserves_inv : preservesInv Validation.Generated.Identity.IdentitySpec Validation.Generated.IdentityStep.IdentityStep := by
  intro s hs
  simp_all

theorem IdentityStep_respects_step : respectsStep Validation.Generated.Identity.IdentitySpec Validation.Generated.IdentityStep.IdentityStep := by
  intro s hs
  simp_all [Candidate.transform]
  rfl

theorem IdentityStep_metric_nonincreasing : metricNonincreasing Validation.Generated.Identity.IdentitySpec Validation.Generated.IdentityStep.IdentityStep := by
  intro s hs
  simp_all [Candidate.transform]
  omega
