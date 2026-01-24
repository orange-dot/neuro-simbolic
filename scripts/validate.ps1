param(
  [string]$Spec = "Arithmetic",
  [string]$Candidate = "StepTowardGoal",
  [string]$Proof = "StepTowardGoal",
  [string]$IrPath = $null,
  [string]$OutDir = "artifacts"
)

$root = Resolve-Path (Join-Path $PSScriptRoot "..")
$project = Join-Path $root "validation"
$timestamp = Get-Date -Format "yyyyMMdd-HHmmss"

$moduleToBuild = $null
$generated = $null
if ($IrPath) {
  $translator = Join-Path $PSScriptRoot "translate-ir.ps1"
  $infoJson = & $translator -IrPath $IrPath
  $info = $infoJson | ConvertFrom-Json
  $Spec = $info.spec
  $Candidate = $info.candidate
  $Proof = $info.proof
  $moduleToBuild = $info.module
  $generated = $info.generated
}

if (-not $moduleToBuild) {
  $runModule = "Validation.ValidationRuns.${Spec}${Candidate}"
  $runModulePath = Join-Path $project "Validation\ValidationRuns\${Spec}${Candidate}.lean"
  if (Test-Path $runModulePath) {
    $moduleToBuild = $runModule
  } else {
    $moduleToBuild = "Validation"
  }
}

$runId = "$Spec-$Candidate-$Proof-$timestamp"
$outRoot = Join-Path $root $OutDir
$out = Join-Path $outRoot $runId

New-Item -ItemType Directory -Force $out | Out-Null

Push-Location $project
$buildLog = Join-Path $out "build.log"
& lake build $moduleToBuild *> $buildLog
$exitCode = $LASTEXITCODE
Pop-Location

if ($generated) {
  $genDir = Join-Path $project "Validation\Generated"
  Copy-Item (Join-Path $genDir $generated.spec_path) (Join-Path $out "spec.lean") -Force
  Copy-Item (Join-Path $genDir $generated.candidate_path) (Join-Path $out "candidate.lean") -Force
  Copy-Item (Join-Path $genDir $generated.proof_path) (Join-Path $out "proof.lean") -Force
  $runPath = Join-Path $genDir $generated.run_path
  if (Test-Path $runPath) {
    Copy-Item $runPath (Join-Path $out "run.lean") -Force
  }
} else {
  Copy-Item (Join-Path $project "Validation\Specs\$Spec.lean") (Join-Path $out "spec.lean") -Force
  Copy-Item (Join-Path $project "Validation\Candidates\$Candidate.lean") (Join-Path $out "candidate.lean") -Force
  Copy-Item (Join-Path $project "Validation\Proofs\$Proof.lean") (Join-Path $out "proof.lean") -Force
}

if ($IrPath) {
  Copy-Item $IrPath (Join-Path $out "ir.json") -Force
}

$metadata = [ordered]@{
  id = $runId
  spec = $Spec
  candidate = $Candidate
  proof = $Proof
  module = $moduleToBuild
  status = if ($exitCode -eq 0) { "proved" } else { "failed" }
  lean_version = (Get-Content (Join-Path $project "lean-toolchain") -ErrorAction SilentlyContinue)
  ir_path = $IrPath
  timestamp = (Get-Date).ToString("o")
}

$metadata | ConvertTo-Json -Depth 3 | Set-Content (Join-Path $out "metadata.json")

Write-Host "Validation complete: $out"
