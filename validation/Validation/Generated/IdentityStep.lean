import Validation.SpecDSL
import Validation.Generated.Identity

def IdentityStep : Candidate Validation.Generated.Identity.IdentitySpec where
  transform := fun s => s
