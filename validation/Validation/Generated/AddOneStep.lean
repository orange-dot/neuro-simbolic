import Validation.SpecDSL
import Validation.Generated.AddOne

def AddOneStep : Candidate Validation.Generated.AddOne.AddOneSpec where
  transform := fun s => (s + 1)
