import Validation.SpecDSL
import Validation.Generated.MaxTwo

def MaxTwoStep : Candidate Validation.Generated.MaxTwo.MaxTwoSpec where
  transform := fun s => (if (s ≥ 5) then s else 5)
