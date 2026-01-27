import Validation.SpecDSL
import Validation.Generated.ConstZero

def ConstZeroStep : Candidate Validation.Generated.ConstZero.ConstZeroSpec where
  transform := fun s => 0
