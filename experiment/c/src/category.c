/**
 * Category theory implementation for domain transfer.
 */

#include <stdlib.h>
#include <string.h>
#include <stdio.h>
#include "../include/category.h"

/* Helper to duplicate string */
static char* str_dup_cat(const char* s) {
    if (!s) return NULL;
    size_t len = strlen(s);
    char* dup = (char*)malloc(len + 1);
    if (dup) memcpy(dup, s, len + 1);
    return dup;
}

Functor* functor_new(const char* name, const char* source, const char* target) {
    Functor* f = (Functor*)calloc(1, sizeof(Functor));
    if (!f) return NULL;

    f->name = str_dup_cat(name);
    f->source_domain = str_dup_cat(source);
    f->target_domain = str_dup_cat(target);
    f->type_map = cJSON_CreateObject();
    f->op_map = cJSON_CreateObject();
    f->preserves = NULL;
    f->preserves_count = 0;
    f->metadata = NULL;

    return f;
}

void functor_free(Functor* f) {
    if (!f) return;
    free(f->name);
    free(f->source_domain);
    free(f->target_domain);
    if (f->type_map) cJSON_Delete(f->type_map);
    if (f->op_map) cJSON_Delete(f->op_map);
    for (int i = 0; i < f->preserves_count; i++) {
        free(f->preserves[i]);
    }
    free(f->preserves);
    if (f->metadata) cJSON_Delete(f->metadata);
    free(f);
}

void functor_map_type(Functor* f, const char* source, const char* target) {
    if (!f || !source || !target || !f->type_map) return;
    cJSON_AddStringToObject(f->type_map, source, target);
}

void functor_map_op(Functor* f, const char* source, const char* target) {
    if (!f || !source || !target || !f->op_map) return;
    cJSON_AddStringToObject(f->op_map, source, target);
}

void functor_set_preserves(Functor* f, const char** props, int count) {
    if (!f) return;

    /* Free existing */
    for (int i = 0; i < f->preserves_count; i++) {
        free(f->preserves[i]);
    }
    free(f->preserves);

    if (!props || count == 0) {
        f->preserves = NULL;
        f->preserves_count = 0;
        return;
    }

    f->preserves = (char**)malloc(count * sizeof(char*));
    if (!f->preserves) {
        f->preserves_count = 0;
        return;
    }

    for (int i = 0; i < count; i++) {
        f->preserves[i] = str_dup_cat(props[i]);
    }
    f->preserves_count = count;
}

bool functor_validate(const Functor* f) {
    if (!f) return false;
    if (!f->name || f->name[0] == '\0') return false;
    if (!f->source_domain || f->source_domain[0] == '\0') return false;
    if (!f->target_domain || f->target_domain[0] == '\0') return false;
    return true;
}

/* Forward declaration for recursive transform */
static cJSON* transform_value(const Functor* f, const cJSON* val);

static cJSON* transform_object(const Functor* f, const cJSON* obj) {
    cJSON* result = cJSON_CreateObject();
    if (!result) return NULL;

    cJSON* child = obj->child;
    while (child) {
        const char* key = child->string;
        cJSON* transformed_val = transform_value(f, child);

        /* Check for operation mapping */
        cJSON* mapped_key = cJSON_GetObjectItem(f->op_map, key);
        if (mapped_key && cJSON_IsString(mapped_key)) {
            cJSON_AddItemToObject(result, mapped_key->valuestring, transformed_val);
        } else {
            cJSON_AddItemToObject(result, key, transformed_val);
        }

        child = child->next;
    }

    return result;
}

static cJSON* transform_array(const Functor* f, const cJSON* arr) {
    cJSON* result = cJSON_CreateArray();
    if (!result) return NULL;

    cJSON* elem = arr->child;
    while (elem) {
        cJSON_AddItemToArray(result, transform_value(f, elem));
        elem = elem->next;
    }

    return result;
}

static cJSON* transform_value(const Functor* f, const cJSON* val) {
    if (!val) return NULL;

    if (cJSON_IsObject(val)) {
        return transform_object(f, val);
    } else if (cJSON_IsArray(val)) {
        return transform_array(f, val);
    } else if (cJSON_IsString(val)) {
        /* Check for type mapping */
        cJSON* mapped = cJSON_GetObjectItem(f->type_map, val->valuestring);
        if (mapped && cJSON_IsString(mapped)) {
            return cJSON_CreateString(mapped->valuestring);
        }
        return cJSON_Duplicate(val, 1);
    } else {
        return cJSON_Duplicate(val, 1);
    }
}

cJSON* functor_apply(const Functor* f, const cJSON* expr) {
    if (!f || !expr) return NULL;
    return transform_value(f, expr);
}

Functor* functor_compose(const Functor* f, const Functor* g) {
    if (!f || !g) return NULL;

    /* Check compatibility */
    if (strcmp(f->target_domain, g->source_domain) != 0) {
        return NULL;
    }

    char name[256];
    snprintf(name, sizeof(name), "%s_then_%s", f->name, g->name);

    Functor* composed = functor_new(name, f->source_domain, g->target_domain);
    if (!composed) return NULL;

    /* Compose type maps */
    cJSON* f_type = f->type_map->child;
    while (f_type) {
        if (cJSON_IsString(f_type)) {
            /* Check if g has a mapping for the intermediate type */
            cJSON* g_mapped = cJSON_GetObjectItem(g->type_map, f_type->valuestring);
            if (g_mapped && cJSON_IsString(g_mapped)) {
                cJSON_AddStringToObject(composed->type_map, f_type->string, g_mapped->valuestring);
            } else {
                cJSON_AddStringToObject(composed->type_map, f_type->string, f_type->valuestring);
            }
        }
        f_type = f_type->next;
    }

    /* Compose op maps */
    cJSON* f_op = f->op_map->child;
    while (f_op) {
        if (cJSON_IsString(f_op)) {
            cJSON* g_mapped = cJSON_GetObjectItem(g->op_map, f_op->valuestring);
            if (g_mapped && cJSON_IsString(g_mapped)) {
                cJSON_AddStringToObject(composed->op_map, f_op->string, g_mapped->valuestring);
            } else {
                cJSON_AddStringToObject(composed->op_map, f_op->string, f_op->valuestring);
            }
        }
        f_op = f_op->next;
    }

    return composed;
}

FunctorRegistry* functor_registry_new(void) {
    FunctorRegistry* r = (FunctorRegistry*)calloc(1, sizeof(FunctorRegistry));
    if (!r) return NULL;

    r->functor_capacity = 16;
    r->functors = (Functor**)calloc(r->functor_capacity, sizeof(Functor*));
    if (!r->functors) {
        free(r);
        return NULL;
    }

    return r;
}

void functor_registry_free(FunctorRegistry* r) {
    if (!r) return;

    for (int i = 0; i < r->functor_count; i++) {
        functor_free(r->functors[i]);
    }
    free(r->functors);
    free(r);
}

bool functor_registry_register(FunctorRegistry* r, Functor* f) {
    if (!r || !f) return false;
    if (!functor_validate(f)) return false;

    /* Expand if needed */
    if (r->functor_count >= r->functor_capacity) {
        int new_cap = r->functor_capacity * 2;
        Functor** new_arr = (Functor**)realloc(r->functors, new_cap * sizeof(Functor*));
        if (!new_arr) return false;
        r->functors = new_arr;
        r->functor_capacity = new_cap;
    }

    r->functors[r->functor_count++] = f;
    return true;
}

Functor* functor_registry_get(FunctorRegistry* r, const char* name) {
    if (!r || !name) return NULL;

    for (int i = 0; i < r->functor_count; i++) {
        if (r->functors[i] && r->functors[i]->name &&
            strcmp(r->functors[i]->name, name) == 0) {
            return r->functors[i];
        }
    }
    return NULL;
}

Functor* functor_registry_find_route(FunctorRegistry* r, const char* source, const char* target) {
    if (!r || !source || !target) return NULL;

    for (int i = 0; i < r->functor_count; i++) {
        Functor* f = r->functors[i];
        if (f && f->source_domain && f->target_domain &&
            strcmp(f->source_domain, source) == 0 &&
            strcmp(f->target_domain, target) == 0) {
            return f;
        }
    }
    return NULL;
}

/* BFS for finding path */
char** functor_registry_find_path(FunctorRegistry* r, const char* source, const char* target, int* out_count) {
    if (out_count) *out_count = 0;
    if (!r || !source || !target) return NULL;

    if (strcmp(source, target) == 0) {
        return NULL; /* Empty path */
    }

    /* Simple BFS - limited implementation */
    #define MAX_QUEUE 100
    char* queue[MAX_QUEUE];
    char* parent_domain[MAX_QUEUE];
    char* parent_functor[MAX_QUEUE];
    int queue_head = 0, queue_tail = 0;

    /* Track visited */
    char* visited[MAX_QUEUE];
    int visited_count = 0;

    queue[queue_tail] = str_dup_cat(source);
    parent_domain[queue_tail] = NULL;
    parent_functor[queue_tail] = NULL;
    queue_tail++;

    visited[visited_count++] = str_dup_cat(source);

    while (queue_head < queue_tail) {
        char* current = queue[queue_head];
        int current_idx = queue_head;
        queue_head++;

        for (int i = 0; i < r->functor_count; i++) {
            Functor* f = r->functors[i];
            if (!f || !f->source_domain || !f->target_domain) continue;

            if (strcmp(f->source_domain, current) != 0) continue;

            /* Check if visited */
            bool is_visited = false;
            for (int v = 0; v < visited_count; v++) {
                if (strcmp(visited[v], f->target_domain) == 0) {
                    is_visited = true;
                    break;
                }
            }
            if (is_visited) continue;

            /* Add to queue */
            if (queue_tail < MAX_QUEUE && visited_count < MAX_QUEUE) {
                queue[queue_tail] = str_dup_cat(f->target_domain);
                parent_domain[queue_tail] = current;
                parent_functor[queue_tail] = str_dup_cat(f->name);
                queue_tail++;
                visited[visited_count++] = str_dup_cat(f->target_domain);

                /* Check if found */
                if (strcmp(f->target_domain, target) == 0) {
                    /* Reconstruct path */
                    char* path_temp[MAX_QUEUE];
                    int path_len = 0;
                    int idx = queue_tail - 1;

                    while (parent_functor[idx]) {
                        path_temp[path_len++] = parent_functor[idx];
                        /* Find parent in queue */
                        for (int j = 0; j < idx; j++) {
                            if (parent_domain[idx] && queue[j] &&
                                strcmp(queue[j], parent_domain[idx]) == 0) {
                                idx = j;
                                break;
                            }
                        }
                    }

                    /* Reverse path */
                    char** result = (char**)malloc(path_len * sizeof(char*));
                    if (result) {
                        for (int p = 0; p < path_len; p++) {
                            result[p] = str_dup_cat(path_temp[path_len - 1 - p]);
                        }
                        if (out_count) *out_count = path_len;
                    }

                    /* Cleanup */
                    for (int v = 0; v < visited_count; v++) free(visited[v]);
                    for (int q = 0; q < queue_tail; q++) {
                        free(queue[q]);
                        free(parent_functor[q]);
                    }

                    return result;
                }
            }
        }
    }

    /* Cleanup */
    for (int v = 0; v < visited_count; v++) free(visited[v]);
    for (int q = 0; q < queue_tail; q++) {
        free(queue[q]);
        free(parent_functor[q]);
    }

    return NULL;
}

void functor_registry_path_free(char** path, int count) {
    if (!path) return;
    for (int i = 0; i < count; i++) {
        free(path[i]);
    }
    free(path);
}

char** functor_registry_list(FunctorRegistry* r, int* out_count) {
    if (out_count) *out_count = 0;
    if (!r || r->functor_count == 0) return NULL;

    char** names = (char**)malloc(r->functor_count * sizeof(char*));
    if (!names) return NULL;

    for (int i = 0; i < r->functor_count; i++) {
        names[i] = str_dup_cat(r->functors[i]->name);
    }

    if (out_count) *out_count = r->functor_count;
    return names;
}

char** functor_registry_list_domains(FunctorRegistry* r, int* out_count) {
    if (out_count) *out_count = 0;
    if (!r || r->functor_count == 0) return NULL;

    /* Collect unique domains */
    char* domains[256];
    int domain_count = 0;

    for (int i = 0; i < r->functor_count; i++) {
        Functor* f = r->functors[i];

        /* Check source */
        bool found = false;
        for (int j = 0; j < domain_count; j++) {
            if (strcmp(domains[j], f->source_domain) == 0) {
                found = true;
                break;
            }
        }
        if (!found && domain_count < 256) {
            domains[domain_count++] = f->source_domain;
        }

        /* Check target */
        found = false;
        for (int j = 0; j < domain_count; j++) {
            if (strcmp(domains[j], f->target_domain) == 0) {
                found = true;
                break;
            }
        }
        if (!found && domain_count < 256) {
            domains[domain_count++] = f->target_domain;
        }
    }

    char** result = (char**)malloc(domain_count * sizeof(char*));
    if (!result) return NULL;

    for (int i = 0; i < domain_count; i++) {
        result[i] = str_dup_cat(domains[i]);
    }

    if (out_count) *out_count = domain_count;
    return result;
}

int functor_registry_functor_count(const FunctorRegistry* r) {
    return r ? r->functor_count : 0;
}

int functor_registry_domain_count(const FunctorRegistry* r) {
    if (!r) return 0;

    int count;
    char** domains = functor_registry_list_domains((FunctorRegistry*)r, &count);
    functor_registry_path_free(domains, count);
    return count;
}
