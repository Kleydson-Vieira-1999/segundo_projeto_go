package main

import (
	"fmt"
	"segundo_projeto/clientes"
	"segundo_projeto/contas"
)

func pagarBolet(conta verificarConta, valorBoleto float64) bool {
	return conta.Sacar(valorBoleto)
}

type verificarConta interface {
	Sacar(valor float64) bool
}

func main() {
	my := contas.ContaCorrente{
		Titular: clientes.Cliente{
			Nome:      "kleydson",
			CPF:       "123.456.789-00",
			Profissao: "Desenvolvedor",
		},
		Agencia: 123,
		Conta:   1234,
	}
	my.Deposit(100)

	g := contas.ContaCorrente{
		Titular: clientes.Cliente{
			Nome:      "guilherme",
			CPF:       "987.654.321-00",
			Profissao: "Designer",
		},
		Agencia: 121,
		Conta:   1231,
	}
	g.Deposit(4)
	my.Transfer(5.4, &g)
	fmt.Println(my, g)

	fmt.Println(my.GetSaldo())
}
