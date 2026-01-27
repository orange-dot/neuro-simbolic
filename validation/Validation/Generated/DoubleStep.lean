import Validation.SpecDSL
import Validation.Generated.Double

def DoubleStep : Candidate Validation.Generated.Double.DoubleSpec where
  transform := fun s => (s * 2)
