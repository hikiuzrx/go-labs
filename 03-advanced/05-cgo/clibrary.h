#ifndef CLIBRARY_H
#define CLIBRARY_H

typedef int (*callback_fcn)(int);
void some_c_func(callback_fcn);

// ACFunction is defined in exports.c and calls back into Go (AGoFunction).
void ACFunction(void);

// Plain data helpers for basics.go.
typedef struct {
    int    id;
    double score;
} point_t;

#define MAX_NAME 32

int     sum_ints(const int *xs, int n);
int    *make_ints(int n);          // malloc'd, caller frees
void    fill_point(point_t *p, int id, double score);

#endif
