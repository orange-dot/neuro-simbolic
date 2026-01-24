import SpecDSL
import Specs.Arithmetic

-- Candidate transform: step toward goal (0)

def StepTowardGoal : Candidate ArithmeticSpec where
  transform := stepTowardGoal
