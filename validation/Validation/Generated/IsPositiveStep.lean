import Validation.SpecDSL
import Validation.Generated.IsPositive

def IsPositiveStep : Candidate Validation.Generated.IsPositive.IsPositiveSpec where
  transform := fun s => s
