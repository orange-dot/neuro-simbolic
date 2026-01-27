import Validation.SpecDSL
import Validation.Generated.TimesTwo

def TimesTwoStep : Candidate Validation.Generated.TimesTwo.TimesTwoSpec where
  transform := fun s => (s * 2)
