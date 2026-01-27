import Validation.SpecDSL
import Validation.Generated.AbsDiff

def AbsDiffStep : Candidate Validation.Generated.AbsDiff.AbsDiffSpec where
  transform := fun s => (if (s > 5) then (s - 5) else (5 - s))
