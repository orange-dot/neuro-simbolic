import Validation.SpecDSL
import Validation.Generated.Halve

def HalveStep : Candidate Validation.Generated.Halve.HalveSpec where
  transform := fun s => (s / 2)
