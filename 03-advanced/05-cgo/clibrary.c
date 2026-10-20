#include <stdio.h>
#include <stdlib.h>
#include "clibrary.h"

void some_c_func(callback_fcn callback)
{
    int arg = 2;
    printf("C.some_c_func(): calling callback with arg = %d\n", arg); fflush(stdout);
    int response = callback(arg);
    printf("C.some_c_func(): callback responded with %d\n", response); fflush(stdout);
}

int sum_ints(const int *xs, int n)
{
    int s = 0;
    for (int i = 0; i < n; i++) s += xs[i];
    return s;
}

int *make_ints(int n)
{
    int *xs = malloc(sizeof(int) * n);
    for (int i = 0; i < n; i++) xs[i] = i * i;
    return xs;
}

void fill_point(point_t *p, int id, double score)
{
    p->id = id;
    p->score = score;
}
