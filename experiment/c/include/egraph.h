/**
 * E-graph implementation for equality saturation.
 *
 * An e-graph efficiently represents equivalence classes of expressions,
 * enabling powerful term rewriting optimizations.
 */

#ifndef EGRAPH_H
#define EGRAPH_H

#include <stdint.h>
#include <stdbool.h>
#include "cJSON.h"

#ifdef __cplusplus
extern "C" {
#endif

/** Unique identifier for an equivalence class */
typedef uint64_t ClassId;

/** Forward declarations */
typedef struct EGraph EGraph;
typedef struct EClass EClass;
typedef struct ENode ENode;
typedef struct AnalysisData AnalysisData;
typedef struct EGraphStats EGraphStats;

/** Analysis data for an e-class */
struct AnalysisData {
    double cost;
    int best_node_idx;  /* -1 if none */
};

/** E-graph statistics */
struct EGraphStats {
    int64_t num_classes;
    int64_t num_nodes;
    int64_t num_merges;
    int64_t num_rewrites;
    int64_t iterations;
    bool saturation_hit;
};

/** A node in the e-graph */
struct ENode {
    char* op;           /* Operator name (e.g., "add", "var") */
    ClassId* children;  /* Array of child class IDs */
    int num_children;
    cJSON* value;       /* Literal value for leaves, NULL otherwise */
    ClassId class_id;   /* Class this node belongs to */
};

/** An equivalence class */
struct EClass {
    ClassId id;
    ENode** nodes;      /* Array of nodes in this class */
    int num_nodes;
    int nodes_capacity;
    ENode** parents;    /* Parent nodes referencing this class */
    int num_parents;
    int parents_capacity;
    AnalysisData data;
};

/**
 * Create a new empty e-graph.
 * @return Pointer to new e-graph, or NULL on allocation failure.
 */
EGraph* egraph_new(void);

/**
 * Free an e-graph and all its resources.
 * @param eg E-graph to free (may be NULL).
 */
void egraph_free(EGraph* eg);

/**
 * Add an expression to the e-graph.
 * @param eg E-graph to add to.
 * @param expr JSON expression to add.
 * @param out_id Output parameter for the class ID.
 * @return 0 on success, -1 on error.
 */
int egraph_add(EGraph* eg, const cJSON* expr, ClassId* out_id);

/**
 * Merge two equivalence classes.
 * @param eg E-graph.
 * @param a First class ID.
 * @param b Second class ID.
 * @return The resulting class ID.
 */
ClassId egraph_merge(EGraph* eg, ClassId a, ClassId b);

/**
 * Rebuild the e-graph after merges.
 * @param eg E-graph to rebuild.
 */
void egraph_rebuild(EGraph* eg);

/**
 * Find the canonical representative of a class.
 * @param eg E-graph.
 * @param id Class ID to find.
 * @return Canonical class ID.
 */
ClassId egraph_find(const EGraph* eg, ClassId id);

/**
 * Extract the best expression from a class.
 * @param eg E-graph.
 * @param id Class ID to extract from.
 * @return JSON expression (caller must free with cJSON_Delete), or NULL.
 */
cJSON* egraph_extract(const EGraph* eg, ClassId id);

/**
 * Get a class by ID.
 * @param eg E-graph.
 * @param id Class ID.
 * @return Pointer to class, or NULL if not found.
 */
const EClass* egraph_get_class(const EGraph* eg, ClassId id);

/**
 * Get the number of classes.
 * @param eg E-graph.
 * @return Number of classes.
 */
int egraph_size(const EGraph* eg);

/**
 * Get the total number of nodes.
 * @param eg E-graph.
 * @return Total node count.
 */
int egraph_total_nodes(const EGraph* eg);

/**
 * Get the current version.
 * @param eg E-graph.
 * @return Version number.
 */
uint64_t egraph_version(const EGraph* eg);

/**
 * Get e-graph statistics.
 * @param eg E-graph.
 * @param out_stats Output parameter for stats.
 */
void egraph_get_stats(const EGraph* eg, EGraphStats* out_stats);

#ifdef __cplusplus
}
#endif

#endif /* EGRAPH_H */
