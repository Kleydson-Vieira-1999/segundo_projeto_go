package contas

import "segundo_projeto/clientes"

type ContaPoupanca struct {
	Titular                  clientes.Cliente
	Agencia, Conta, Operacao int
	saldo                    float64
}

func (c *ContaPoupanca) Withdraw(valueToDebit float64) bool {
	debit := false

	if c.saldo >= valueToDebit && valueToDebit > 0 {
		c.saldo -= valueToDebit
		debit = true
	}
	return debit
}

func (c *ContaPoupanca) Deposit(valueToDeposit float64) bool {
	if valueToDeposit > 0 {
		c.saldo += valueToDeposit
		return true
	}
	return false
}

func (c *ContaPoupanca) GetSaldo() float64 {
	return c.saldo
}
