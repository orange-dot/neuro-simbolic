import Validation.SpecDSL
import Validation.Specs.Arithmetic

-- Candidate transform: step toward goal (0)

def StepTowardGoal : Candidate ArithmeticSpec where
  transform := stepTowardGoal
