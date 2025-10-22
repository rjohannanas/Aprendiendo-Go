package main

import (
	"fmt"
	"reflect" //el typoof devuelve el tipo de dato, busca el paquete reflect
	"strconv"
)

func main() {
	//primera forma de declarar-----------------
	var mensaje string
	mensaje = "primer mensaje"
	pr(mensaje)

	//aca si va el var
	//segunda forma de declarar-----------------
	var mensaje2 string = "2do mensaje"
	pr(mensaje2)

	//reasignaicion
	mensaje = "nuevo valor de mensaje"
	pr(mensaje)

	/*
		mensaje3 string = "3rcer mensaje"
		pr(mensaje3) --> ilegal xd
	*/
	//tercera forma de declarar---------------
	var mensaje3 = "3er mensaje"
	pr(mensaje3)

	//tambien se puede concatenar entre estrings
	pr(mensaje2 + " " + mensaje3)

	/*
		//reasignacion
		mensaje = 6 -->error, por su tipado fuerte
	*/

	var num1 = 96 //sobreentiende que es int
	var num2 int = 4

	fmt.Println(num1)
	fmt.Println(num2)
	fmt.Println(num1 + num2)
	pr("")

	num2 = num2 + 5 // esto es 9
	fmt.Println(num2)
	fmt.Println(num2 - 1)

	//concatenar entre tipos diferentes
	fmt.Println("concatenar: ", num2+num1-5)
	pr("")

	//Reflect del import-------------------------
	fmt.Println(reflect.TypeOf(num2))
	fmt.Println()

	//sea num3
	var num3 int64 = 3
	num3 += 2
	fmt.Println(num3)
	fmt.Println(reflect.TypeOf(num3))
	fmt.Println()

	//usando floats, por defecto se asigna como float64
	var num4 = 6.7
	fmt.Println(reflect.TypeOf(num4))
	fmt.Println()

	//float32?
	var num5 float32 = 6.7
	fmt.Println(reflect.TypeOf(num5))
	fmt.Println()

	//no se puede sumar int con float64 ni con float
	//fmt.Println(num4 + num5)
	//fmt.Println(num3 + num4)
	//fmt.Println(num3 + num5)
	//fmt.Println(num2 + num3)

	pr(mensaje3 + strconv.Itoa(num1))

	fmt.Println(float32(num4) + num5)
	fmt.Println(float64(num5)) //se corrompe, aunque igual pasa de float32 a float64

}

//
//
//
//
//FUNCIONES AUXILIARES

func pr(a string) { //acá ya no va el var

	fmt.Println(a)
	fmt.Println()
}

/*
no se puede volver a declara o sobreescribir
func pr(a int) {
	fmt.Println(a)
	fmt.Println()
}
*/
