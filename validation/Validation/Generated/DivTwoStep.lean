import Validation.SpecDSL
import Validation.Generated.DivTwo

def DivTwoStep : Candidate Validation.Generated.DivTwo.DivTwoSpec where
  transform := fun s => (s / 2)
