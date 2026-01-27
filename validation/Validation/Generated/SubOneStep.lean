import Validation.SpecDSL
import Validation.Generated.SubOne

def SubOneStep : Candidate Validation.Generated.SubOne.SubOneSpec where
  transform := fun s => (s - 1)
