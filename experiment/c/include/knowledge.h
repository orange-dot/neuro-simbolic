/**
 * Knowledge graph for proof reuse and semantic retrieval.
 *
 * Provides a graph-based store for specs, proofs, lemmas, and their relationships.
 */

#ifndef KNOWLEDGE_H
#define KNOWLEDGE_H

#include <stdint.h>
#include <stdbool.h>
#include "cJSON.h"

#ifdef __cplusplus
extern "C" {
#endif

/** Forward declarations */
typedef struct KNode KNode;
typedef struct KEdge KEdge;
typedef struct GraphStore GraphStore;
typedef struct QueryResult QueryResult;

/** Node types */
typedef enum {
    NODE_TYPE_SPEC = 0,
    NODE_TYPE_CANDIDATE = 1,
    NODE_TYPE_PROOF = 2,
    NODE_TYPE_LEMMA = 3,
    NODE_TYPE_CONCEPT = 4,
    NODE_TYPE_DOMAIN = 5
} NodeType;

/** Edge types */
typedef enum {
    EDGE_TYPE_PROVES = 0,
    EDGE_TYPE_DEPENDS_ON = 1,
    EDGE_TYPE_SIMILAR_TO = 2,
    EDGE_TYPE_GENERALIZES = 3,
    EDGE_TYPE_SPECIALIZES = 4,
    EDGE_TYPE_USES = 5,
    EDGE_TYPE_DERIVED_FROM = 6,
    EDGE_TYPE_BELONGS_TO = 7
} EdgeType;

/** Node represents a node in the knowledge graph */
struct KNode {
    char* id;
    NodeType type;
    char* name;
    char* description;
    cJSON* content;             /* JSON content, may be NULL */
    cJSON* metadata;            /* JSON object, may be NULL */
    double* embedding;          /* Vector embedding, may be NULL */
    int embedding_len;
    char* created_at;
    char* updated_at;
};

/** Edge represents a directed edge between two nodes */
struct KEdge {
    char* id;
    EdgeType type;
    char* from_id;
    char* to_id;
    double weight;
    cJSON* metadata;            /* JSON object, may be NULL */
    char* created_at;
};

/** Query result with relevance score */
struct QueryResult {
    KNode* node;
    double score;
    char* match_reason;
};

/** Graph store */
struct GraphStore {
    KNode** nodes;
    int node_count;
    int node_capacity;
    KEdge** edges;
    int edge_count;
    int edge_capacity;
};

/**
 * Get string representation of node type.
 * @param type Node type.
 * @return Static string (do not free).
 */
const char* node_type_to_string(NodeType type);

/**
 * Get string representation of edge type.
 * @param type Edge type.
 * @return Static string (do not free).
 */
const char* edge_type_to_string(EdgeType type);

/**
 * Create a new node.
 * @param type Node type.
 * @param name Node name.
 * @return New node (caller must free with knode_free).
 */
KNode* knode_new(NodeType type, const char* name);

/**
 * Free a node.
 * @param node Node to free (may be NULL).
 */
void knode_free(KNode* node);

/**
 * Set node content.
 * @param node Node to update.
 * @param content JSON content (will be copied).
 */
void knode_set_content(KNode* node, const cJSON* content);

/**
 * Create a new edge.
 * @param type Edge type.
 * @param from_id Source node ID.
 * @param to_id Target node ID.
 * @return New edge (caller must free with kedge_free).
 */
KEdge* kedge_new(EdgeType type, const char* from_id, const char* to_id);

/**
 * Free an edge.
 * @param edge Edge to free (may be NULL).
 */
void kedge_free(KEdge* edge);

/**
 * Create a new graph store.
 * @return New graph store (caller must free with graph_store_free).
 */
GraphStore* graph_store_new(void);

/**
 * Free a graph store.
 * @param store Store to free (may be NULL).
 */
void graph_store_free(GraphStore* store);

/**
 * Add a node to the graph.
 * @param store Store to add to.
 * @param node Node to add (ownership transferred to store).
 * @return Node ID.
 */
const char* graph_store_add_node(GraphStore* store, KNode* node);

/**
 * Get a node by ID.
 * @param store Store to search.
 * @param id Node ID.
 * @return Node pointer (owned by store), or NULL if not found.
 */
KNode* graph_store_get_node(GraphStore* store, const char* id);

/**
 * Remove a node and its edges.
 * @param store Store to remove from.
 * @param id Node ID.
 * @return true if removed, false if not found.
 */
bool graph_store_remove_node(GraphStore* store, const char* id);

/**
 * Add an edge to the graph.
 * @param store Store to add to.
 * @param edge Edge to add (ownership transferred to store).
 * @return Edge ID.
 */
const char* graph_store_add_edge(GraphStore* store, KEdge* edge);

/**
 * Get an edge by ID.
 * @param store Store to search.
 * @param id Edge ID.
 * @return Edge pointer (owned by store), or NULL if not found.
 */
KEdge* graph_store_get_edge(GraphStore* store, const char* id);

/**
 * Get outgoing edges from a node.
 * @param store Store to search.
 * @param node_id Node ID.
 * @param out_count Output parameter for number of edges.
 * @return Array of edge pointers (caller must free array, not edges), or NULL.
 */
KEdge** graph_store_get_outgoing_edges(GraphStore* store, const char* node_id, int* out_count);

/**
 * Get incoming edges to a node.
 * @param store Store to search.
 * @param node_id Node ID.
 * @param out_count Output parameter for number of edges.
 * @return Array of edge pointers (caller must free array, not edges), or NULL.
 */
KEdge** graph_store_get_incoming_edges(GraphStore* store, const char* node_id, int* out_count);

/**
 * Get all nodes of a specific type.
 * @param store Store to search.
 * @param type Node type.
 * @param out_count Output parameter for number of nodes.
 * @return Array of node pointers (caller must free array, not nodes), or NULL.
 */
KNode** graph_store_get_nodes_by_type(GraphStore* store, NodeType type, int* out_count);

/**
 * Get the number of nodes.
 * @param store Store to query.
 * @return Number of nodes.
 */
int graph_store_node_count(const GraphStore* store);

/**
 * Get the number of edges.
 * @param store Store to query.
 * @return Number of edges.
 */
int graph_store_edge_count(const GraphStore* store);

/**
 * Find nodes by name prefix.
 * @param store Store to search.
 * @param prefix Name prefix.
 * @param out_count Output parameter for number of nodes.
 * @return Array of node pointers (caller must free array), or NULL.
 */
KNode** graph_store_find_by_name_prefix(GraphStore* store, const char* prefix, int* out_count);

/**
 * Find path between two nodes.
 * @param store Store to search.
 * @param from_id Source node ID.
 * @param to_id Target node ID.
 * @param out_count Output parameter for path length.
 * @return Array of node IDs (caller must free array and strings), or NULL if no path.
 */
char** graph_store_find_path(GraphStore* store, const char* from_id, const char* to_id, int* out_count);

/**
 * Free a path array.
 * @param path Path to free.
 * @param count Path length.
 */
void graph_store_path_free(char** path, int count);

/**
 * Free a query result.
 * @param result Result to free (may be NULL).
 */
void query_result_free(QueryResult* result);

#ifdef __cplusplus
}
#endif

#endif /* KNOWLEDGE_H */
