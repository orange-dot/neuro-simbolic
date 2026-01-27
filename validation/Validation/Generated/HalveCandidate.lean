import Validation.SpecDSL
import Validation.Generated.Halve

def HalveCandidate : Candidate Validation.Generated.Halve.HalveSpec where
  transform := fun s => (s' = (s / 2))
