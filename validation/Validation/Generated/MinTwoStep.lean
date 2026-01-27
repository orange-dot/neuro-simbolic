import Validation.SpecDSL
import Validation.Generated.MinTwo

def MinTwoStep : Candidate Validation.Generated.MinTwo.MinTwoSpec where
  transform := fun s => (if (s ≤ 5) then s else 5)
