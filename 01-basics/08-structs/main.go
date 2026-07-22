package main

import "fmt"

type Point struct {
	X, Y int
}
type Line struct {
	P1, P2 Point
}

func main() {
	// structs
	// structs are basically like C structs object type declaration well in go they're passed by value by default that's mostly everything there is to it
	p := Point{1, 2}
	fmt.Println("p's value is ", p)
	// we can declare struct object or literal by giving values to fields by order or by names
	p2 := Point{Y: 2, X: 3}
	fmt.Println("p2's value is ", p2)
	// or when giving value to one param the other is the default value of it's type so in our example here 0 by default
	p3 := Point{X: 4}
	fmt.Println("p3's value is ", p3)

	// accessing struct literal's fields is by the . like most languages :
	fmt.Println("X's value is ", p.X)

	p4 := p
	p4.X = 6
	fmt.Println(p)
	//in oroder to modify value of struct lietral u need to pass it's address
	pa := &p
	pa.X = 5
	fmt.Println("p new value is ", p)

	l := Line{p3, p2}
	fmt.Println(l)

	// slice/array of structs works like any other slice
	points := []Point{p, p2, p3, {5, 6}}
	fmt.Println("points is ", points)

	// range gives you a COPY of each element, so mutating the loop var does nothing to the slice
	for _, pt := range points {
		pt.X = 100
	}
	fmt.Println("points after range mutation attempt ", points)

	// to mutate in place you have to index back into the slice
	for i := range points {
		points[i].X *= 2
	}
	fmt.Println("points after in-place mutation ", points)

	// go has no builtin map()/filter() for slices, so "mapping" a slice of structs
	// into something else is just a for loop building a new slice
	xs := make([]int, 0, len(points))
	for _, pt := range points {
		xs = append(xs, pt.X)
	}
	fmt.Println("xs (mapped from points.X) is ", xs)

	// since generics (go 1.18+) you can write a reusable Map helper for the functional style
	doubled := Map(points, func(pt Point) Point {
		return Point{pt.X * 2, pt.Y * 2}
	})
	fmt.Println("doubled is ", doubled)

}

// Map applies f to every element of s and returns a new slice with the results
func Map[T, U any](s []T, f func(T) U) []U {
	result := make([]U, len(s))
	for i, v := range s {
		result[i] = f(v)
	}
	return result
}
