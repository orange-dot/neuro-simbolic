import Validation.SpecDSL
import Validation.Generated.Double

def DoubleCandidate : Candidate Validation.Generated.Double.DoubleSpec where
  transform := fun s => (s' = (s + s))
