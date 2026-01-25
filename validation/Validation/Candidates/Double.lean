import Validation.SpecDSL
import Validation.Specs.NonAuto

-- Candidate transform: double

def DoubleCandidate : Candidate NonAutoSpec where
  transform := fun s => s * 2
