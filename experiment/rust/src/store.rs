//! Artifact storage using JSON files.
//!
//! Provides persistent storage for proof artifacts with querying capabilities.

use serde::{Deserialize, Serialize};
use sha2::{Digest, Sha256};
use std::collections::HashMap;
use std::fs;
use std::path::{Path, PathBuf};

/// Artifact represents a stored proof artifact.
#[derive(Clone, Debug, Serialize, Deserialize)]
pub struct Artifact {
    pub id: String,
    pub spec_name: String,
    pub candidate_name: String,
    pub proof_name: String,
    pub success: bool,
    pub timestamp: String,
    pub duration: i64, // nanoseconds
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub error_message: String,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub metrics: Option<MetricData>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub ir_hash: Option<String>,
}

/// MetricData stores metrics inline in artifacts.
#[derive(Clone, Debug, Serialize, Deserialize)]
pub struct MetricData {
    pub duration_ms: i64,
    pub proof_steps: i32,
    pub complexity: i32,
    pub reuse_ratio: f64,
    pub error_count: i32,
    pub warning_count: i32,
    #[serde(default, skip_serializing_if = "HashMap::is_empty")]
    pub additional: HashMap<String, f64>,
}

impl Default for MetricData {
    fn default() -> Self {
        MetricData {
            duration_ms: 0,
            proof_steps: 0,
            complexity: 0,
            reuse_ratio: 0.0,
            error_count: 0,
            warning_count: 0,
            additional: HashMap::new(),
        }
    }
}

/// MetricPoint represents a single metric measurement at a point in time.
#[derive(Clone, Debug, Serialize, Deserialize)]
pub struct MetricPoint {
    pub timestamp: String,
    pub value: f64,
    pub success: bool,
}

/// Store manages proof artifacts using JSON files.
pub struct Store {
    dir: PathBuf,
}

impl Store {
    /// Create a new store.
    pub fn new(dir: &Path) -> std::io::Result<Self> {
        fs::create_dir_all(dir)?;
        Ok(Store {
            dir: dir.to_path_buf(),
        })
    }

    /// Save stores an artifact and returns its ID.
    pub fn save(&self, mut artifact: Artifact) -> std::io::Result<String> {
        // Generate content-based ID
        let content = format!(
            "{}:{}:{}:{}:{}",
            artifact.spec_name,
            artifact.candidate_name,
            artifact.proof_name,
            artifact.timestamp,
            artifact.error_message
        );

        let mut hasher = Sha256::new();
        hasher.update(content.as_bytes());
        let hash = hasher.finalize();
        artifact.id = hex::encode(&hash[..8]); // First 8 bytes = 16 hex chars

        // Serialize to JSON
        let data = serde_json::to_string_pretty(&artifact)
            .map_err(|e| std::io::Error::new(std::io::ErrorKind::InvalidData, e))?;

        // Write atomically
        let path = self.dir.join(format!("{}.json", artifact.id));
        let tmp_path = self.dir.join(format!("{}.json.tmp", artifact.id));

        fs::write(&tmp_path, data)?;
        fs::rename(&tmp_path, &path)?;

        Ok(artifact.id)
    }

    /// Load retrieves an artifact by ID.
    pub fn load(&self, id: &str) -> std::io::Result<Artifact> {
        let path = self.dir.join(format!("{}.json", id));
        let data = fs::read_to_string(&path)?;
        serde_json::from_str(&data)
            .map_err(|e| std::io::Error::new(std::io::ErrorKind::InvalidData, e))
    }

    /// List returns all artifact IDs.
    pub fn list(&self) -> std::io::Result<Vec<String>> {
        let entries = fs::read_dir(&self.dir)?;
        let mut ids = Vec::new();

        for entry in entries {
            let entry = entry?;
            let path = entry.path();
            if path.extension().map_or(false, |ext| ext == "json") {
                if let Some(stem) = path.file_stem() {
                    ids.push(stem.to_string_lossy().to_string());
                }
            }
        }

        Ok(ids)
    }

    /// FindBySpec returns artifacts for a given spec name.
    pub fn find_by_spec(&self, spec_name: &str) -> std::io::Result<Vec<Artifact>> {
        let ids = self.list()?;
        let mut artifacts = Vec::new();

        for id in ids {
            if let Ok(artifact) = self.load(&id) {
                if artifact.spec_name == spec_name {
                    artifacts.push(artifact);
                }
            }
        }

        Ok(artifacts)
    }

    /// Delete removes an artifact.
    pub fn delete(&self, id: &str) -> std::io::Result<()> {
        let path = self.dir.join(format!("{}.json", id));
        fs::remove_file(path)
    }

    /// FindByIRHash returns artifacts with a matching IR hash.
    pub fn find_by_ir_hash(&self, ir_hash: &str) -> std::io::Result<Vec<Artifact>> {
        let ids = self.list()?;
        let mut artifacts = Vec::new();

        for id in ids {
            if let Ok(artifact) = self.load(&id) {
                if artifact.ir_hash.as_deref() == Some(ir_hash) {
                    artifacts.push(artifact);
                }
            }
        }

        Ok(artifacts)
    }

    /// GetLatestSuccessful returns the most recent successful artifact for a spec.
    pub fn get_latest_successful(&self, spec_name: &str) -> std::io::Result<Option<Artifact>> {
        let artifacts = self.find_by_spec(spec_name)?;

        let latest = artifacts
            .into_iter()
            .filter(|a| a.success)
            .max_by(|a, b| a.timestamp.cmp(&b.timestamp));

        Ok(latest)
    }

    /// GetBestByMetric returns the artifact with the best value for a specific metric.
    pub fn get_best_by_metric(
        &self,
        spec_name: &str,
        metric_name: &str,
    ) -> std::io::Result<Option<Artifact>> {
        let artifacts = self.find_by_spec(spec_name)?;

        let is_lower_better = matches!(
            metric_name,
            "duration_ms" | "proof_steps" | "complexity" | "error_count"
        );

        let mut best: Option<(Artifact, f64)> = None;

        for artifact in artifacts {
            if let Some(ref metrics) = artifact.metrics {
                let val = match metric_name {
                    "duration_ms" => Some(metrics.duration_ms as f64),
                    "proof_steps" => Some(metrics.proof_steps as f64),
                    "complexity" => Some(metrics.complexity as f64),
                    "reuse_ratio" => Some(metrics.reuse_ratio),
                    "error_count" => Some(metrics.error_count as f64),
                    _ => metrics.additional.get(metric_name).copied(),
                };

                if let Some(val) = val {
                    match &best {
                        None => best = Some((artifact, val)),
                        Some((_, best_val)) => {
                            if (is_lower_better && val < *best_val)
                                || (!is_lower_better && val > *best_val)
                            {
                                best = Some((artifact, val));
                            }
                        }
                    }
                }
            }
        }

        Ok(best.map(|(a, _)| a))
    }

    /// GetMetricHistory returns metric values over time for a spec.
    pub fn get_metric_history(
        &self,
        spec_name: &str,
        metric_name: &str,
    ) -> std::io::Result<Vec<MetricPoint>> {
        let artifacts = self.find_by_spec(spec_name)?;
        let mut points = Vec::new();

        for artifact in artifacts {
            if let Some(ref metrics) = artifact.metrics {
                let val = match metric_name {
                    "duration_ms" => Some(metrics.duration_ms as f64),
                    "proof_steps" => Some(metrics.proof_steps as f64),
                    "complexity" => Some(metrics.complexity as f64),
                    "reuse_ratio" => Some(metrics.reuse_ratio),
                    "error_count" => Some(metrics.error_count as f64),
                    _ => metrics.additional.get(metric_name).copied(),
                };

                if let Some(value) = val {
                    points.push(MetricPoint {
                        timestamp: artifact.timestamp.clone(),
                        value,
                        success: artifact.success,
                    });
                }
            }
        }

        Ok(points)
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use std::time::{SystemTime, UNIX_EPOCH};

    fn temp_dir() -> PathBuf {
        let ts = SystemTime::now()
            .duration_since(UNIX_EPOCH)
            .unwrap()
            .as_nanos();
        std::env::temp_dir().join(format!("store_test_{}", ts))
    }

    fn make_artifact(spec: &str, candidate: &str) -> Artifact {
        Artifact {
            id: String::new(),
            spec_name: spec.to_string(),
            candidate_name: candidate.to_string(),
            proof_name: "auto".to_string(),
            success: true,
            timestamp: "2024-01-01T12:00:00Z".to_string(),
            duration: 100_000_000,
            error_message: String::new(),
            metrics: None,
            ir_hash: None,
        }
    }

    #[test]
    fn test_new_store() {
        let dir = temp_dir();
        let store = Store::new(&dir).unwrap();
        assert!(store.dir.exists());
        fs::remove_dir_all(dir).ok();
    }

    #[test]
    fn test_save_generates_id() {
        let dir = temp_dir();
        let store = Store::new(&dir).unwrap();

        let artifact = make_artifact("test", "test");
        let id = store.save(artifact).unwrap();

        assert_eq!(id.len(), 16);
        assert!(id.chars().all(|c| c.is_ascii_hexdigit()));

        fs::remove_dir_all(dir).ok();
    }

    #[test]
    fn test_save_load_roundtrip() {
        let dir = temp_dir();
        let store = Store::new(&dir).unwrap();

        let mut artifact = make_artifact("countdown", "decrement");
        artifact.metrics = Some(MetricData {
            duration_ms: 150,
            proof_steps: 42,
            complexity: 10,
            reuse_ratio: 0.5,
            error_count: 0,
            warning_count: 1,
            additional: HashMap::new(),
        });

        let id = store.save(artifact.clone()).unwrap();
        let loaded = store.load(&id).unwrap();

        assert_eq!(loaded.spec_name, "countdown");
        assert_eq!(loaded.candidate_name, "decrement");
        assert!(loaded.success);

        fs::remove_dir_all(dir).ok();
    }

    #[test]
    fn test_load_nonexistent() {
        let dir = temp_dir();
        let store = Store::new(&dir).unwrap();

        let result = store.load("nonexistent");
        assert!(result.is_err());

        fs::remove_dir_all(dir).ok();
    }

    #[test]
    fn test_list_empty() {
        let dir = temp_dir();
        let store = Store::new(&dir).unwrap();

        let ids = store.list().unwrap();
        assert!(ids.is_empty());

        fs::remove_dir_all(dir).ok();
    }

    #[test]
    fn test_list_multiple() {
        let dir = temp_dir();
        let store = Store::new(&dir).unwrap();

        let mut a1 = make_artifact("spec1", "c1");
        a1.timestamp = "2024-01-01T12:00:00Z".to_string();
        let mut a2 = make_artifact("spec2", "c2");
        a2.timestamp = "2024-01-01T12:00:01Z".to_string();
        let mut a3 = make_artifact("spec3", "c3");
        a3.timestamp = "2024-01-01T12:00:02Z".to_string();

        store.save(a1).unwrap();
        store.save(a2).unwrap();
        store.save(a3).unwrap();

        let ids = store.list().unwrap();
        assert_eq!(ids.len(), 3);

        fs::remove_dir_all(dir).ok();
    }

    #[test]
    fn test_delete() {
        let dir = temp_dir();
        let store = Store::new(&dir).unwrap();

        let artifact = make_artifact("test", "test");
        let id = store.save(artifact).unwrap();

        assert!(store.load(&id).is_ok());
        store.delete(&id).unwrap();
        assert!(store.load(&id).is_err());

        fs::remove_dir_all(dir).ok();
    }

    #[test]
    fn test_find_by_spec() {
        let dir = temp_dir();
        let store = Store::new(&dir).unwrap();

        let mut a1 = make_artifact("myspec", "c1");
        a1.timestamp = "2024-01-01T12:00:00Z".to_string();
        let mut a2 = make_artifact("other", "c2");
        a2.timestamp = "2024-01-01T12:00:01Z".to_string();
        let mut a3 = make_artifact("myspec", "c3");
        a3.timestamp = "2024-01-01T12:00:02Z".to_string();

        store.save(a1).unwrap();
        store.save(a2).unwrap();
        store.save(a3).unwrap();

        let results = store.find_by_spec("myspec").unwrap();
        assert_eq!(results.len(), 2);

        fs::remove_dir_all(dir).ok();
    }
}
