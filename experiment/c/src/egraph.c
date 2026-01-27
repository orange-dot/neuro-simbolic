/**
 * E-graph implementation for equality saturation.
 */

#include "egraph.h"
#include <stdlib.h>
#include <string.h>
#include <stdio.h>

/* Internal hash table for hashcons */
typedef struct HashEntry {
    char* key;
    ClassId value;
    struct HashEntry* next;
} HashEntry;

typedef struct HashMap {
    HashEntry** buckets;
    int num_buckets;
    int size;
} HashMap;

/* Internal class storage */
typedef struct ClassEntry {
    ClassId id;
    EClass* class;
    struct ClassEntry* next;
} ClassEntry;

/* Pending merge pair */
typedef struct MergePair {
    ClassId a;
    ClassId b;
    struct MergePair* next;
} MergePair;

/* E-graph internal structure */
struct EGraph {
    ClassEntry** class_buckets;
    int num_class_buckets;
    HashMap* hashcons;
    MergePair* pending;
    uint64_t next_id;
    uint64_t version;
    EGraphStats stats;
};

/* Hash function */
static unsigned int hash_string(const char* str) {
    unsigned int hash = 5381;
    int c;
    while ((c = *str++)) {
        hash = ((hash << 5) + hash) + c;
    }
    return hash;
}

/* HashMap functions */
static HashMap* hashmap_new(int num_buckets) {
    HashMap* hm = calloc(1, sizeof(HashMap));
    if (!hm) return NULL;
    hm->buckets = calloc(num_buckets, sizeof(HashEntry*));
    if (!hm->buckets) {
        free(hm);
        return NULL;
    }
    hm->num_buckets = num_buckets;
    return hm;
}

static void hashmap_free(HashMap* hm) {
    if (!hm) return;
    for (int i = 0; i < hm->num_buckets; i++) {
        HashEntry* e = hm->buckets[i];
        while (e) {
            HashEntry* next = e->next;
            free(e->key);
            free(e);
            e = next;
        }
    }
    free(hm->buckets);
    free(hm);
}

static bool hashmap_get(HashMap* hm, const char* key, ClassId* out) {
    unsigned int idx = hash_string(key) % hm->num_buckets;
    HashEntry* e = hm->buckets[idx];
    while (e) {
        if (strcmp(e->key, key) == 0) {
            *out = e->value;
            return true;
        }
        e = e->next;
    }
    return false;
}

static void hashmap_put(HashMap* hm, const char* key, ClassId value) {
    unsigned int idx = hash_string(key) % hm->num_buckets;
    HashEntry* e = malloc(sizeof(HashEntry));
    e->key = strdup(key);
    e->value = value;
    e->next = hm->buckets[idx];
    hm->buckets[idx] = e;
    hm->size++;
}

static void hashmap_clear(HashMap* hm) {
    for (int i = 0; i < hm->num_buckets; i++) {
        HashEntry* e = hm->buckets[i];
        while (e) {
            HashEntry* next = e->next;
            free(e->key);
            free(e);
            e = next;
        }
        hm->buckets[i] = NULL;
    }
    hm->size = 0;
}

/* ENode functions */
static ENode* enode_new(const char* op) {
    ENode* n = calloc(1, sizeof(ENode));
    if (!n) return NULL;
    n->op = strdup(op);
    return n;
}

static void enode_free(ENode* n) {
    if (!n) return;
    free(n->op);
    free(n->children);
    if (n->value) cJSON_Delete(n->value);
    free(n);
}

static ENode* enode_clone(const ENode* n) {
    ENode* clone = calloc(1, sizeof(ENode));
    if (!clone) return NULL;
    clone->op = strdup(n->op);
    clone->class_id = n->class_id;
    if (n->num_children > 0) {
        clone->children = malloc(n->num_children * sizeof(ClassId));
        memcpy(clone->children, n->children, n->num_children * sizeof(ClassId));
        clone->num_children = n->num_children;
    }
    if (n->value) {
        clone->value = cJSON_Duplicate(n->value, 1);
    }
    return clone;
}

/* EClass functions */
static EClass* eclass_new(ClassId id) {
    EClass* c = calloc(1, sizeof(EClass));
    if (!c) return NULL;
    c->id = id;
    c->nodes_capacity = 4;
    c->nodes = malloc(c->nodes_capacity * sizeof(ENode*));
    c->parents_capacity = 4;
    c->parents = malloc(c->parents_capacity * sizeof(ENode*));
    c->data.best_node_idx = -1;
    return c;
}

static void eclass_free(EClass* c) {
    if (!c) return;
    for (int i = 0; i < c->num_nodes; i++) {
        enode_free(c->nodes[i]);
    }
    free(c->nodes);
    /* Parents are owned by other classes, don't free them */
    free(c->parents);
    free(c);
}

static void eclass_add_node(EClass* c, ENode* n) {
    if (c->num_nodes >= c->nodes_capacity) {
        c->nodes_capacity *= 2;
        c->nodes = realloc(c->nodes, c->nodes_capacity * sizeof(ENode*));
    }
    c->nodes[c->num_nodes++] = n;
}

static void eclass_add_parent(EClass* c, ENode* n) {
    if (c->num_parents >= c->parents_capacity) {
        c->parents_capacity *= 2;
        c->parents = realloc(c->parents, c->parents_capacity * sizeof(ENode*));
    }
    c->parents[c->num_parents++] = n;
}

/* Get/put class by ID */
static EClass* egraph_get_class_internal(EGraph* eg, ClassId id) {
    unsigned int idx = (unsigned int)(id % 256);
    ClassEntry* e = eg->class_buckets[idx];
    while (e) {
        if (e->id == id) return e->class;
        e = e->next;
    }
    return NULL;
}

static void egraph_put_class(EGraph* eg, EClass* c) {
    unsigned int idx = (unsigned int)(c->id % 256);
    ClassEntry* e = malloc(sizeof(ClassEntry));
    e->id = c->id;
    e->class = c;
    e->next = eg->class_buckets[idx];
    eg->class_buckets[idx] = e;
}

static void egraph_remove_class(EGraph* eg, ClassId id) {
    unsigned int idx = (unsigned int)(id % 256);
    ClassEntry** pp = &eg->class_buckets[idx];
    while (*pp) {
        if ((*pp)->id == id) {
            ClassEntry* toremove = *pp;
            *pp = toremove->next;
            /* Don't free the class itself, just the entry */
            free(toremove);
            return;
        }
        pp = &(*pp)->next;
    }
}

/* Node cost calculation */
static double node_cost(EGraph* eg, const ENode* n) {
    double base = 2.0;
    if (strcmp(n->op, "var") == 0 || strcmp(n->op, "nat") == 0 || strcmp(n->op, "bool") == 0) {
        base = 1.0;
    } else if (strcmp(n->op, "add") == 0 || strcmp(n->op, "sub") == 0) {
        base = 2.0;
    } else if (strcmp(n->op, "mul") == 0) {
        base = 3.0;
    } else if (strcmp(n->op, "div") == 0) {
        base = 4.0;
    } else if (strcmp(n->op, "pred") == 0 || strcmp(n->op, "succ") == 0) {
        base = 1.5;
    }

    for (int i = 0; i < n->num_children; i++) {
        EClass* child = egraph_get_class_internal(eg, n->children[i]);
        if (child) {
            base += child->data.cost;
        }
    }
    return base;
}

/* Canonicalize a node for hashcons */
static char* canonicalize(EGraph* eg, const ENode* n) {
    cJSON* json;
    if (n->value) {
        json = cJSON_CreateObject();
        cJSON_AddItemToObject(json, n->op, cJSON_Duplicate(n->value, 1));
    } else {
        cJSON* children = cJSON_CreateArray();
        for (int i = 0; i < n->num_children; i++) {
            cJSON_AddItemToArray(children, cJSON_CreateNumber((double)egraph_find(eg, n->children[i])));
        }
        json = cJSON_CreateObject();
        cJSON_AddStringToObject(json, "op", n->op);
        cJSON_AddItemToObject(json, "children", children);
    }
    char* str = cJSON_PrintUnformatted(json);
    cJSON_Delete(json);
    return str;
}

/* Public functions */

EGraph* egraph_new(void) {
    EGraph* eg = calloc(1, sizeof(EGraph));
    if (!eg) return NULL;

    eg->class_buckets = calloc(256, sizeof(ClassEntry*));
    eg->num_class_buckets = 256;
    eg->hashcons = hashmap_new(1024);
    eg->next_id = 1;

    if (!eg->class_buckets || !eg->hashcons) {
        egraph_free(eg);
        return NULL;
    }

    return eg;
}

void egraph_free(EGraph* eg) {
    if (!eg) return;

    /* Free all classes */
    for (int i = 0; i < eg->num_class_buckets; i++) {
        ClassEntry* e = eg->class_buckets[i];
        while (e) {
            ClassEntry* next = e->next;
            eclass_free(e->class);
            free(e);
            e = next;
        }
    }
    free(eg->class_buckets);

    /* Free pending merges */
    MergePair* p = eg->pending;
    while (p) {
        MergePair* next = p->next;
        free(p);
        p = next;
    }

    hashmap_free(eg->hashcons);
    free(eg);
}

static int egraph_add_internal(EGraph* eg, const cJSON* expr, ClassId* out_id);

static ClassId add_node_to_graph(EGraph* eg, ENode* n) {
    char* canonical = canonicalize(eg, n);

    ClassId existing;
    if (hashmap_get(eg->hashcons, canonical, &existing)) {
        free(canonical);
        enode_free(n);
        return existing;
    }

    ClassId id = eg->next_id++;
    n->class_id = id;

    EClass* c = eclass_new(id);
    c->data.cost = node_cost(eg, n);
    c->data.best_node_idx = 0;
    eclass_add_node(c, n);

    /* Update parent pointers */
    for (int i = 0; i < n->num_children; i++) {
        EClass* child = egraph_get_class_internal(eg, n->children[i]);
        if (child) {
            eclass_add_parent(child, n);
        }
    }

    egraph_put_class(eg, c);
    hashmap_put(eg->hashcons, canonical, id);
    free(canonical);

    eg->version++;
    eg->stats.num_classes++;
    eg->stats.num_nodes++;

    return id;
}

static int egraph_add_internal(EGraph* eg, const cJSON* expr, ClassId* out_id) {
    if (!cJSON_IsObject(expr)) {
        return -1;
    }

    cJSON* child = expr->child;
    if (!child) {
        return -1;
    }

    const char* op = child->string;

    if (strcmp(op, "var") == 0) {
        if (!cJSON_IsString(child)) return -1;
        ENode* n = enode_new("var");
        n->value = cJSON_CreateString(child->valuestring);
        *out_id = add_node_to_graph(eg, n);
        return 0;
    }

    if (strcmp(op, "nat") == 0) {
        if (!cJSON_IsNumber(child)) return -1;
        ENode* n = enode_new("nat");
        n->value = cJSON_CreateNumber(child->valuedouble);
        *out_id = add_node_to_graph(eg, n);
        return 0;
    }

    if (strcmp(op, "bool") == 0) {
        if (!cJSON_IsBool(child)) return -1;
        ENode* n = enode_new("bool");
        n->value = cJSON_CreateBool(cJSON_IsTrue(child));
        *out_id = add_node_to_graph(eg, n);
        return 0;
    }

    /* Operator with children */
    ENode* n = enode_new(op);

    if (cJSON_IsArray(child)) {
        int count = cJSON_GetArraySize(child);
        n->children = malloc(count * sizeof(ClassId));
        n->num_children = count;

        int i = 0;
        cJSON* elem;
        cJSON_ArrayForEach(elem, child) {
            ClassId child_id;
            if (egraph_add_internal(eg, elem, &child_id) < 0) {
                enode_free(n);
                return -1;
            }
            n->children[i++] = child_id;
        }
    } else if (cJSON_IsObject(child)) {
        n->children = malloc(sizeof(ClassId));
        n->num_children = 1;
        if (egraph_add_internal(eg, child, &n->children[0]) < 0) {
            enode_free(n);
            return -1;
        }
    } else {
        enode_free(n);
        return -1;
    }

    *out_id = add_node_to_graph(eg, n);
    return 0;
}

int egraph_add(EGraph* eg, const cJSON* expr, ClassId* out_id) {
    return egraph_add_internal(eg, expr, out_id);
}

ClassId egraph_find(const EGraph* eg, ClassId id) {
    /* Simple implementation without path compression */
    (void)eg;
    return id;
}

ClassId egraph_merge(EGraph* eg, ClassId a, ClassId b) {
    a = egraph_find(eg, a);
    b = egraph_find(eg, b);

    if (a == b) return a;

    EClass* ca = egraph_get_class_internal(eg, a);
    EClass* cb = egraph_get_class_internal(eg, b);

    if (!ca || !cb) return a;

    /* Merge smaller into larger */
    ClassId keep, remove;
    EClass *keep_class, *remove_class;
    if (ca->num_nodes >= cb->num_nodes) {
        keep = a; remove = b;
        keep_class = ca; remove_class = cb;
    } else {
        keep = b; remove = a;
        keep_class = cb; remove_class = ca;
    }

    /* Move nodes */
    for (int i = 0; i < remove_class->num_nodes; i++) {
        ENode* n = remove_class->nodes[i];
        n->class_id = keep;
        eclass_add_node(keep_class, n);
    }
    remove_class->num_nodes = 0;

    /* Update cost */
    if (remove_class->data.cost < keep_class->data.cost) {
        keep_class->data.cost = remove_class->data.cost;
    }

    /* Move parents */
    for (int i = 0; i < remove_class->num_parents; i++) {
        eclass_add_parent(keep_class, remove_class->parents[i]);

        /* Schedule parent rebuilds */
        MergePair* mp = malloc(sizeof(MergePair));
        mp->a = remove_class->parents[i]->class_id;
        mp->b = remove_class->parents[i]->class_id;
        mp->next = eg->pending;
        eg->pending = mp;
    }
    remove_class->num_parents = 0;

    egraph_remove_class(eg, remove);
    eclass_free(remove_class);

    eg->version++;
    eg->stats.num_merges++;
    eg->stats.num_classes--;

    return keep;
}

void egraph_rebuild(EGraph* eg) {
    while (eg->pending) {
        MergePair* p = eg->pending;
        eg->pending = p->next;
        egraph_merge(eg, p->a, p->b);
        free(p);
    }

    /* Rebuild hashcons */
    hashmap_clear(eg->hashcons);

    for (int i = 0; i < eg->num_class_buckets; i++) {
        ClassEntry* e = eg->class_buckets[i];
        while (e) {
            EClass* c = e->class;
            for (int j = 0; j < c->num_nodes; j++) {
                char* canonical = canonicalize(eg, c->nodes[j]);
                ClassId existing;
                if (hashmap_get(eg->hashcons, canonical, &existing)) {
                    if (existing != c->id) {
                        MergePair* mp = malloc(sizeof(MergePair));
                        mp->a = existing;
                        mp->b = c->id;
                        mp->next = eg->pending;
                        eg->pending = mp;
                    }
                } else {
                    hashmap_put(eg->hashcons, canonical, c->id);
                }
                free(canonical);
            }
            e = e->next;
        }
    }
}

static cJSON* node_to_json(const EGraph* eg, const ENode* n);

cJSON* egraph_extract(const EGraph* eg, ClassId id) {
    EClass* c = egraph_get_class_internal((EGraph*)eg, id);
    if (!c) return NULL;

    ENode* n = NULL;
    if (c->data.best_node_idx >= 0 && c->data.best_node_idx < c->num_nodes) {
        n = c->nodes[c->data.best_node_idx];
    } else if (c->num_nodes > 0) {
        n = c->nodes[0];
    }

    if (!n) return NULL;
    return node_to_json(eg, n);
}

static cJSON* node_to_json(const EGraph* eg, const ENode* n) {
    if (n->value) {
        cJSON* obj = cJSON_CreateObject();
        cJSON_AddItemToObject(obj, n->op, cJSON_Duplicate(n->value, 1));
        return obj;
    }

    cJSON* obj = cJSON_CreateObject();

    if (n->num_children == 1) {
        cJSON* child = egraph_extract(eg, n->children[0]);
        cJSON_AddItemToObject(obj, n->op, child);
    } else {
        cJSON* arr = cJSON_CreateArray();
        for (int i = 0; i < n->num_children; i++) {
            cJSON* child = egraph_extract(eg, n->children[i]);
            cJSON_AddItemToArray(arr, child);
        }
        cJSON_AddItemToObject(obj, n->op, arr);
    }

    return obj;
}

const EClass* egraph_get_class(const EGraph* eg, ClassId id) {
    return egraph_get_class_internal((EGraph*)eg, id);
}

int egraph_size(const EGraph* eg) {
    return (int)eg->stats.num_classes;
}

int egraph_total_nodes(const EGraph* eg) {
    return (int)eg->stats.num_nodes;
}

uint64_t egraph_version(const EGraph* eg) {
    return eg->version;
}

void egraph_get_stats(const EGraph* eg, EGraphStats* out_stats) {
    *out_stats = eg->stats;
}
