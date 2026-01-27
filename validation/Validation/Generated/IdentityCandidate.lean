import Validation.SpecDSL
import Validation.Generated.Identity

def IdentityCandidate : Candidate Validation.Generated.Identity.IdentitySpec where
  transform := fun s => (s' = s)
