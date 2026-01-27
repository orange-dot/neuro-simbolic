import Validation.SpecDSL
import Validation.Generated.IsZero

def IsZeroStep : Candidate Validation.Generated.IsZero.IsZeroSpec where
  transform := fun s => 0
