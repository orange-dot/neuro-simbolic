/**
 * Category theory abstractions for domain transfer.
 *
 * Provides functors for mapping specifications and proofs between domains.
 */

#ifndef CATEGORY_H
#define CATEGORY_H

#include <stdbool.h>
#include "cJSON.h"

#ifdef __cplusplus
extern "C" {
#endif

/** Forward declarations */
typedef struct Functor Functor;
typedef struct FunctorRegistry FunctorRegistry;

/** Functor represents a mapping between categories (domains) */
struct Functor {
    char* name;
    char* source_domain;
    char* target_domain;
    cJSON* type_map;        /* JSON object: source_type -> target_type */
    cJSON* op_map;          /* JSON object: source_op -> target_op */
    char** preserves;       /* Array of preserved properties */
    int preserves_count;
    cJSON* metadata;        /* JSON object, may be NULL */
};

/** Functor registry */
struct FunctorRegistry {
    Functor** functors;
    int functor_count;
    int functor_capacity;
};

/**
 * Create a new functor.
 * @param name Functor name.
 * @param source Source domain.
 * @param target Target domain.
 * @return New functor (caller must free with functor_free).
 */
Functor* functor_new(const char* name, const char* source, const char* target);

/**
 * Free a functor.
 * @param f Functor to free (may be NULL).
 */
void functor_free(Functor* f);

/**
 * Add a type mapping.
 * @param f Functor to modify.
 * @param source Source type.
 * @param target Target type.
 */
void functor_map_type(Functor* f, const char* source, const char* target);

/**
 * Add an operation mapping.
 * @param f Functor to modify.
 * @param source Source operation.
 * @param target Target operation.
 */
void functor_map_op(Functor* f, const char* source, const char* target);

/**
 * Set preserved properties.
 * @param f Functor to modify.
 * @param props Array of property names.
 * @param count Number of properties.
 */
void functor_set_preserves(Functor* f, const char** props, int count);

/**
 * Validate a functor.
 * @param f Functor to validate.
 * @return true if valid, false otherwise.
 */
bool functor_validate(const Functor* f);

/**
 * Apply functor to transform an expression.
 * @param f Functor to apply.
 * @param expr Expression to transform.
 * @return Transformed expression (caller must free with cJSON_Delete).
 */
cJSON* functor_apply(const Functor* f, const cJSON* expr);

/**
 * Compose two functors (f then g).
 * @param f First functor.
 * @param g Second functor.
 * @return Composed functor (caller must free), or NULL on error.
 */
Functor* functor_compose(const Functor* f, const Functor* g);

/**
 * Create a new functor registry.
 * @return New registry (caller must free with functor_registry_free).
 */
FunctorRegistry* functor_registry_new(void);

/**
 * Free a functor registry.
 * @param r Registry to free (may be NULL).
 */
void functor_registry_free(FunctorRegistry* r);

/**
 * Register a functor.
 * @param r Registry to add to.
 * @param f Functor to add (ownership transferred).
 * @return true on success, false on error.
 */
bool functor_registry_register(FunctorRegistry* r, Functor* f);

/**
 * Get a functor by name.
 * @param r Registry to search.
 * @param name Functor name.
 * @return Functor pointer (owned by registry), or NULL.
 */
Functor* functor_registry_get(FunctorRegistry* r, const char* name);

/**
 * Find a direct functor from source to target.
 * @param r Registry to search.
 * @param source Source domain.
 * @param target Target domain.
 * @return Functor pointer (owned by registry), or NULL.
 */
Functor* functor_registry_find_route(FunctorRegistry* r, const char* source, const char* target);

/**
 * Find path of functors from source to target.
 * @param r Registry to search.
 * @param source Source domain.
 * @param target Target domain.
 * @param out_count Output parameter for path length.
 * @return Array of functor names (caller must free array and strings), or NULL.
 */
char** functor_registry_find_path(FunctorRegistry* r, const char* source, const char* target, int* out_count);

/**
 * Free a path array.
 * @param path Path to free.
 * @param count Path length.
 */
void functor_registry_path_free(char** path, int count);

/**
 * List all functor names.
 * @param r Registry to list.
 * @param out_count Output parameter for count.
 * @return Array of names (caller must free array and strings), or NULL.
 */
char** functor_registry_list(FunctorRegistry* r, int* out_count);

/**
 * List all domains.
 * @param r Registry to list.
 * @param out_count Output parameter for count.
 * @return Array of domain names (caller must free array and strings), or NULL.
 */
char** functor_registry_list_domains(FunctorRegistry* r, int* out_count);

/**
 * Get functor count.
 * @param r Registry to query.
 * @return Number of functors.
 */
int functor_registry_functor_count(const FunctorRegistry* r);

/**
 * Get domain count.
 * @param r Registry to query.
 * @return Number of domains.
 */
int functor_registry_domain_count(const FunctorRegistry* r);

#ifdef __cplusplus
}
#endif

#endif /* CATEGORY_H */
