import Validation.SpecDSL
import Validation.Generated.ConstZero

def ConstZeroCandidate : Candidate Validation.Generated.ConstZero.ConstZeroSpec where
  transform := fun s => (s' = 0)
