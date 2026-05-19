package examples

func Somando(numeros ...int) int {
	resultadoDaSoma := 0
	for _, numero := range numeros {
		resultadoDaSoma += numero
	}
	return resultadoDaSoma
}

// fmt.Println(Somando(1))
// fmt.Println(Somando(1,1))
// fmt.Println(Somando(1,1,1))
// fmt.Println(Somando(1,1,2,4))
