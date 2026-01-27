import Validation.SpecDSL
import Validation.Generated.Square

def SquareStep : Candidate Validation.Generated.Square.SquareSpec where
  transform := fun s => (s * s)
