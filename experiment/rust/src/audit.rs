//! Audit trail and compliance tracking module.
//!
//! Provides cryptographically-chained audit entries for tracking all system operations.

use serde::{Deserialize, Serialize};
use std::collections::HashMap;
use std::time::{SystemTime, UNIX_EPOCH};
use sha2::{Sha256, Digest};

/// Entry type for audit entries.
#[derive(Clone, Debug, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "snake_case")]
pub enum EntryType {
    Validation,
    Candidate,
    ProofAccept,
    ProofReject,
    ConfigChange,
    Rewrite,
    Repair,
    SystemStart,
    SystemStop,
}

impl std::fmt::Display for EntryType {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        match self {
            EntryType::Validation => write!(f, "validation"),
            EntryType::Candidate => write!(f, "candidate"),
            EntryType::ProofAccept => write!(f, "proof_accept"),
            EntryType::ProofReject => write!(f, "proof_reject"),
            EntryType::ConfigChange => write!(f, "config_change"),
            EntryType::Rewrite => write!(f, "rewrite"),
            EntryType::Repair => write!(f, "repair"),
            EntryType::SystemStart => write!(f, "system_start"),
            EntryType::SystemStop => write!(f, "system_stop"),
        }
    }
}

/// A single audit trail entry.
#[derive(Clone, Debug, Serialize, Deserialize)]
pub struct Entry {
    pub id: String,
    #[serde(rename = "type")]
    pub entry_type: EntryType,
    pub timestamp: String,
    pub actor: String,
    pub action: String,
    pub subject: String,
    #[serde(default, skip_serializing_if = "HashMap::is_empty")]
    pub details: HashMap<String, serde_json::Value>,
    pub previous_hash: String,
    pub hash: String,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub signature: Option<String>,
}

impl Entry {
    /// Compute the hash of an entry (excluding hash and signature fields).
    pub fn compute_hash(&self) -> String {
        let hashable = serde_json::json!({
            "id": self.id,
            "type": self.entry_type,
            "timestamp": self.timestamp,
            "actor": self.actor,
            "action": self.action,
            "subject": self.subject,
            "details": self.details,
            "previous_hash": self.previous_hash,
        });

        let json_str = serde_json::to_string(&hashable).unwrap_or_default();
        let mut hasher = Sha256::new();
        hasher.update(json_str.as_bytes());
        hex::encode(hasher.finalize())
    }
}

/// Audit trail manager.
pub struct Trail {
    entries: Vec<Entry>,
    last_hash: String,
    actor: String,
}

impl Trail {
    /// Create a new audit trail.
    pub fn new(actor: &str) -> Self {
        Trail {
            entries: Vec::new(),
            last_hash: String::new(),
            actor: actor.to_string(),
        }
    }

    /// Generate a unique entry ID.
    fn generate_id() -> String {
        let now = SystemTime::now()
            .duration_since(UNIX_EPOCH)
            .unwrap_or_default();
        format!("{}.{:09}", now.as_secs(), now.subsec_nanos())
    }

    /// Get current timestamp as ISO 8601 string.
    fn timestamp() -> String {
        let now = SystemTime::now()
            .duration_since(UNIX_EPOCH)
            .unwrap_or_default();
        // Simplified timestamp format
        format!("{}Z", now.as_secs())
    }

    /// Record a new entry.
    pub fn record(
        &mut self,
        entry_type: EntryType,
        action: &str,
        subject: &str,
        details: HashMap<String, serde_json::Value>,
    ) -> &Entry {
        let mut entry = Entry {
            id: Self::generate_id(),
            entry_type,
            timestamp: Self::timestamp(),
            actor: self.actor.clone(),
            action: action.to_string(),
            subject: subject.to_string(),
            details,
            previous_hash: self.last_hash.clone(),
            hash: String::new(),
            signature: None,
        };

        entry.hash = entry.compute_hash();
        self.last_hash = entry.hash.clone();
        self.entries.push(entry);

        self.entries.last().unwrap()
    }

    /// Record a validation attempt.
    pub fn record_validation(
        &mut self,
        spec_name: &str,
        candidate_name: &str,
        success: bool,
        duration_ms: i64,
    ) -> &Entry {
        let mut details = HashMap::new();
        details.insert("spec_name".to_string(), serde_json::json!(spec_name));
        details.insert("candidate_name".to_string(), serde_json::json!(candidate_name));
        details.insert("success".to_string(), serde_json::json!(success));
        details.insert("duration_ms".to_string(), serde_json::json!(duration_ms));

        let action = if success { "validation_succeeded" } else { "validation_failed" };
        let subject = format!("{}/{}", spec_name, candidate_name);

        self.record(EntryType::Validation, action, &subject, details)
    }

    /// Record a proof decision.
    pub fn record_proof_decision(&mut self, accept: bool, reason: &str) -> &Entry {
        let entry_type = if accept { EntryType::ProofAccept } else { EntryType::ProofReject };
        let action = if accept { "proof_accepted" } else { "proof_rejected" };

        let mut details = HashMap::new();
        details.insert("reason".to_string(), serde_json::json!(reason));

        self.record(entry_type, action, "", details)
    }

    /// Record a rewrite operation.
    pub fn record_rewrite(&mut self, rule_name: &str, original: &str, rewritten: &str) -> &Entry {
        let mut details = HashMap::new();
        details.insert("rule".to_string(), serde_json::json!(rule_name));
        details.insert("original".to_string(), serde_json::json!(original));
        details.insert("rewritten".to_string(), serde_json::json!(rewritten));

        let action = format!("applied_rule_{}", rule_name);
        self.record(EntryType::Rewrite, &action, rule_name, details)
    }

    /// Record system start.
    pub fn record_system_start(&mut self) -> &Entry {
        let mut details = HashMap::new();
        details.insert("version".to_string(), serde_json::json!("1.0.0"));
        self.record(EntryType::SystemStart, "system_started", "system", details)
    }

    /// Record system stop.
    pub fn record_system_stop(&mut self) -> &Entry {
        self.record(EntryType::SystemStop, "system_stopped", "system", HashMap::new())
    }

    /// Get all entries.
    pub fn get_entries(&self) -> &[Entry] {
        &self.entries
    }

    /// Get entries by type.
    pub fn get_entries_by_type(&self, entry_type: EntryType) -> Vec<&Entry> {
        self.entries.iter().filter(|e| e.entry_type == entry_type).collect()
    }

    /// Verify the integrity of the audit trail.
    pub fn verify(&self) -> (bool, Vec<String>) {
        let mut errors = Vec::new();
        let mut previous_hash = String::new();

        for (i, entry) in self.entries.iter().enumerate() {
            // Check chain linkage
            if entry.previous_hash != previous_hash {
                errors.push(format!(
                    "entry {}: chain broken (expected {}, got {})",
                    i, previous_hash, entry.previous_hash
                ));
            }

            // Verify hash
            let expected_hash = entry.compute_hash();
            if entry.hash != expected_hash {
                errors.push(format!(
                    "entry {}: hash mismatch (expected {}, got {})",
                    i, expected_hash, entry.hash
                ));
            }

            previous_hash = entry.hash.clone();
        }

        (errors.is_empty(), errors)
    }

    /// Get summary statistics.
    pub fn summarize(&self) -> Summary {
        let mut by_type: HashMap<String, i32> = HashMap::new();
        let mut validation_total = 0;
        let mut validation_succeeded = 0;

        for entry in &self.entries {
            let type_str = entry.entry_type.to_string();
            *by_type.entry(type_str).or_insert(0) += 1;

            if entry.entry_type == EntryType::Validation {
                validation_total += 1;
                if let Some(serde_json::Value::Bool(true)) = entry.details.get("success") {
                    validation_succeeded += 1;
                }
            }
        }

        let validation_rate = if validation_total > 0 {
            validation_succeeded as f64 / validation_total as f64
        } else {
            0.0
        };

        let (valid, _) = self.verify();

        Summary {
            total_entries: self.entries.len() as i32,
            by_type,
            validation_stats: ValidationStats {
                total: validation_total,
                succeeded: validation_succeeded,
                failed: validation_total - validation_succeeded,
                success_rate: validation_rate,
            },
            integrity_valid: valid,
        }
    }
}

/// Summary of the audit trail.
#[derive(Clone, Debug, Serialize, Deserialize)]
pub struct Summary {
    pub total_entries: i32,
    pub by_type: HashMap<String, i32>,
    pub validation_stats: ValidationStats,
    pub integrity_valid: bool,
}

/// Validation statistics.
#[derive(Clone, Debug, Serialize, Deserialize)]
pub struct ValidationStats {
    pub total: i32,
    pub succeeded: i32,
    pub failed: i32,
    pub success_rate: f64,
}

/// Compute hash of two values concatenated.
pub fn hash_pair(left: &str, right: &str) -> String {
    let combined = format!("{}{}", left, right);
    let mut hasher = Sha256::new();
    hasher.update(combined.as_bytes());
    hex::encode(hasher.finalize())
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_new_trail() {
        let trail = Trail::new("test_actor");
        assert_eq!(trail.get_entries().len(), 0);
    }

    #[test]
    fn test_record_entry() {
        let mut trail = Trail::new("test");
        trail.record(EntryType::Validation, "test", "subject", HashMap::new());
        assert_eq!(trail.get_entries().len(), 1);
    }

    #[test]
    fn test_chain_integrity() {
        let mut trail = Trail::new("test");
        trail.record_system_start();
        trail.record_validation("spec1", "cand1", true, 100);
        trail.record_system_stop();

        let (valid, errors) = trail.verify();
        assert!(valid, "Chain should be valid: {:?}", errors);
    }

    #[test]
    fn test_hash_is_computed() {
        let mut trail = Trail::new("test");
        trail.record_system_start();

        let entry = &trail.get_entries()[0];
        assert!(!entry.hash.is_empty());
        assert_eq!(entry.hash.len(), 64); // SHA256 hex
    }

    #[test]
    fn test_summary() {
        let mut trail = Trail::new("test");
        trail.record_validation("s1", "c1", true, 100);
        trail.record_validation("s2", "c2", true, 100);
        trail.record_validation("s3", "c3", false, 100);

        let summary = trail.summarize();
        assert_eq!(summary.total_entries, 3);
        assert_eq!(summary.validation_stats.total, 3);
        assert_eq!(summary.validation_stats.succeeded, 2);
        assert_eq!(summary.validation_stats.failed, 1);
    }
}
