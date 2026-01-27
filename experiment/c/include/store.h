/**
 * Artifact storage using JSON files.
 *
 * Provides persistent storage for proof artifacts with querying capabilities.
 */

#ifndef STORE_H
#define STORE_H

#include <stdint.h>
#include <stdbool.h>
#include "cJSON.h"

#ifdef __cplusplus
extern "C" {
#endif

/** Forward declarations */
typedef struct Artifact Artifact;
typedef struct MetricData MetricData;
typedef struct MetricPoint MetricPoint;
typedef struct Store Store;

/** MetricData stores metrics inline in artifacts */
struct MetricData {
    int64_t duration_ms;
    int proof_steps;
    int complexity;
    double reuse_ratio;
    int error_count;
    int warning_count;
    cJSON* additional;      /* JSON object, may be NULL */
};

/** Artifact represents a stored proof artifact */
struct Artifact {
    char* id;
    char* spec_name;
    char* candidate_name;
    char* proof_name;
    bool success;
    char* timestamp;
    int64_t duration;       /* nanoseconds */
    char* error_message;    /* may be NULL */
    MetricData* metrics;    /* may be NULL */
    char* ir_hash;          /* may be NULL */
};

/** MetricPoint represents a single metric measurement at a point in time */
struct MetricPoint {
    char* timestamp;
    double value;
    bool success;
};

/** Store manages proof artifacts using JSON files */
struct Store {
    char* dir;
};

/**
 * Create a new metric data structure.
 * @return New MetricData (caller must free with metric_data_free).
 */
MetricData* metric_data_new(void);

/**
 * Free metric data.
 * @param data MetricData to free (may be NULL).
 */
void metric_data_free(MetricData* data);

/**
 * Create a new artifact.
 * @return New Artifact (caller must free with artifact_free).
 */
Artifact* artifact_new(void);

/**
 * Free an artifact.
 * @param artifact Artifact to free (may be NULL).
 */
void artifact_free(Artifact* artifact);

/**
 * Convert artifact to JSON.
 * @param artifact Artifact to convert.
 * @return cJSON object (caller must free with cJSON_Delete), or NULL on error.
 */
cJSON* artifact_to_json(const Artifact* artifact);

/**
 * Parse artifact from JSON.
 * @param json JSON object to parse.
 * @return New Artifact (caller must free), or NULL on error.
 */
Artifact* artifact_from_json(const cJSON* json);

/**
 * Free a metric point.
 * @param point MetricPoint to free (may be NULL).
 */
void metric_point_free(MetricPoint* point);

/**
 * Create a new store.
 * @param dir Directory path for storage.
 * @return New Store (caller must free with store_free), or NULL on error.
 */
Store* store_new(const char* dir);

/**
 * Free a store.
 * @param store Store to free (may be NULL).
 */
void store_free(Store* store);

/**
 * Save an artifact and returns its ID.
 * @param store Store to save to.
 * @param artifact Artifact to save (ID will be generated).
 * @return Generated ID (caller must free), or NULL on error.
 */
char* store_save(Store* store, Artifact* artifact);

/**
 * Load an artifact by ID.
 * @param store Store to load from.
 * @param id Artifact ID.
 * @return Loaded Artifact (caller must free), or NULL on error.
 */
Artifact* store_load(const Store* store, const char* id);

/**
 * List all artifact IDs.
 * @param store Store to list.
 * @param out_count Output parameter for number of IDs.
 * @return Array of ID strings (caller must free array and strings), or NULL.
 */
char** store_list(const Store* store, int* out_count);

/**
 * Free a list of IDs.
 * @param ids Array of IDs to free.
 * @param count Number of IDs.
 */
void store_list_free(char** ids, int count);

/**
 * Find artifacts by spec name.
 * @param store Store to search.
 * @param spec_name Spec name to filter by.
 * @param out_count Output parameter for number of artifacts.
 * @return Array of Artifacts (caller must free array and artifacts), or NULL.
 */
Artifact** store_find_by_spec(const Store* store, const char* spec_name, int* out_count);

/**
 * Free an array of artifacts.
 * @param artifacts Array to free.
 * @param count Number of artifacts.
 */
void store_artifacts_free(Artifact** artifacts, int count);

/**
 * Delete an artifact.
 * @param store Store to delete from.
 * @param id Artifact ID to delete.
 * @return 0 on success, -1 on error.
 */
int store_delete(Store* store, const char* id);

/**
 * Find artifacts by IR hash.
 * @param store Store to search.
 * @param ir_hash IR hash to filter by.
 * @param out_count Output parameter for number of artifacts.
 * @return Array of Artifacts (caller must free), or NULL.
 */
Artifact** store_find_by_ir_hash(const Store* store, const char* ir_hash, int* out_count);

/**
 * Get the most recent successful artifact for a spec.
 * @param store Store to search.
 * @param spec_name Spec name to filter by.
 * @return Latest successful Artifact (caller must free), or NULL if none.
 */
Artifact* store_get_latest_successful(const Store* store, const char* spec_name);

/**
 * Get the artifact with the best value for a specific metric.
 * @param store Store to search.
 * @param spec_name Spec name to filter by.
 * @param metric_name Name of metric to optimize.
 * @return Best Artifact (caller must free), or NULL if none.
 */
Artifact* store_get_best_by_metric(const Store* store, const char* spec_name, const char* metric_name);

/**
 * Get metric values over time for a spec.
 * @param store Store to search.
 * @param spec_name Spec name to filter by.
 * @param metric_name Name of metric to retrieve.
 * @param out_count Output parameter for number of points.
 * @return Array of MetricPoints (caller must free), or NULL.
 */
MetricPoint** store_get_metric_history(const Store* store, const char* spec_name, const char* metric_name, int* out_count);

/**
 * Free an array of metric points.
 * @param points Array to free.
 * @param count Number of points.
 */
void store_metric_points_free(MetricPoint** points, int count);

#ifdef __cplusplus
}
#endif

#endif /* STORE_H */
