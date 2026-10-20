package main

/*
#include <stdio.h>

// Defined here, not in gateway.go, because gateway.go has //export.
int callOnMeGo(int); // matches the prototype cgo generates

int callOnMeGo_cgo(int in)
{
    printf("C.callOnMeGo_cgo(): called with arg = %d\n", in); fflush(stdout);
    return callOnMeGo(in);
}
*/
import "C"
