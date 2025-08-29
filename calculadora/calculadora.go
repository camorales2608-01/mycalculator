package mycalculator

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type calc struct{}

// Receiver function (calc). Permite a calc tener este método adentro
func (calc) operate(entrada string, operador string) int {
	entradaLimpia := strings.Split(entrada, operador)
	operador1 := parsear(entradaLimpia[0])
	operador2 := parsear(entradaLimpia[1])

	switch operador {
	case "+":
		//		fmt.Println(operador1 + operador2)
		return operador1 + operador2
	case "-":
		//		fmt.Println(operador1 - operador2)
		return operador1 - operador2
	case "*":
		//		fmt.Println(operador1 * operador2)
		return operador1 * operador2
	case "/":
		//		fmt.Println(operador1 / operador2)
		return operador1 / operador2
	default:
		fmt.Println("Operación no válida")
		return 0
	}
}

func parsear(entrada string) int {
	operador, _ := strconv.Atoi(entrada)
	return operador
}

func LeerEntrada() string {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	return scanner.Text()

}

//

// Primero instalar GIT en LAPTOP
//git --version    //para saber versión
//
//go mod init github.com/camorales2608-01/mycalculator
//git remote add origin https://github.com/camorales2608-01/mycalculator.git
//git add .
//git commit -m 'Commit Inicial'   //no funciona, primero hacer la siguiente instrucción
//git config --global user.email "camorales2608@gmail.com"
////git commit -m 'Commit Inicial'
//git push origin master    //no funciona averigual con git branch
//git branch      para saber que colocar por master. Indica "main"
//git push origin main
// git tag v1.0.0
