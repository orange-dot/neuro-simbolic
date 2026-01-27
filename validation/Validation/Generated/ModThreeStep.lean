import Validation.SpecDSL
import Validation.Generated.ModThree

def ModThreeStep : Candidate Validation.Generated.ModThree.ModThreeSpec where
  transform := fun s => (s % 3)
