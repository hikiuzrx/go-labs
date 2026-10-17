package main

import (
	"fmt"
	"reflect"
)

type Animal interface {
	bark()
}

type dog struct {
	Name string
	Age  int
}

func (*dog) bark() {
	fmt.Println("wof wof")
}

// law1 — reflection goes from an interface value to a reflection object.
// Passing `a` into this function is itself the conversion to `any` that
// glues a type descriptor onto the value; TypeOf/ValueOf just unpack it.
func law1(a any) {
	t := reflect.TypeOf(a)
	v := reflect.ValueOf(a)
	fmt.Println("type:", t)
	fmt.Println("kind:", v.Kind())
	fmt.Println("value:", v)
}

// law2 — reflection goes from a reflection object back to an interface
// value via Value.Interface(), the inverse of ValueOf.
func law2(a any) {
	v := reflect.ValueOf(a)
	back := v.Interface().(dog)
	fmt.Println("recovered:", back)
}

// law3 — to modify a reflection object, the value must be settable.
// v was built from a plain dog, so it's a copy: SetString would panic here.
// Only a pointer's Elem() is addressable/settable.
func law3(a *dog) {
	v := reflect.ValueOf(a)
	fmt.Println("pointer kind (not settable):", v.Kind(), v.CanSet())

	elem := v.Elem()
	fmt.Println("elem kind (settable):", elem.Kind(), elem.CanSet())

	elem.FieldByName("Name").SetString("skidoo")
	elem.FieldByName("Age").SetInt(99)
}

// walkStruct mirrors what encoding/json does to every struct it marshals:
// pair each field's metadata (from Type) with its data (from Value) at the
// same index, and read struct tags as plain strings off the type.
func walkStruct(a any) {
	t := reflect.TypeOf(a)
	v := reflect.ValueOf(a)
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		value := v.Field(i)
		fmt.Printf("  %s (%s) = %v\n", field.Name, field.Type, value)
	}
}

func main() {
	d := dog{Name: "roxy", Age: 3}
	d.bark()

	fmt.Println("\n-- law 1: interface value -> reflection object --")
	law1(d)

	fmt.Println("\n-- law 2: reflection object -> interface value --")
	law2(d)

	fmt.Println("\n-- law 3: settability requires a pointer + Elem() --")
	law3(&d)
	fmt.Println("mutated via reflection:", d)

	fmt.Println("\n-- walking d's fields (what encoding/json does per struct) --")
	walkStruct(d)
}
