package contas

import "segundo_projeto/clientes"

type ContaCorrente struct {
	Titular        clientes.Cliente
	Agencia, Conta int
	saldo          float64
}

func (c *ContaCorrente) Withdraw(valueToDebit float64) bool {
	debit := false

	if c.saldo >= valueToDebit && valueToDebit > 0 {
		c.saldo -= valueToDebit
		debit = true
	}
	return debit
}

func (c *ContaCorrente) Deposit(valueToDeposit float64) bool {
	if valueToDeposit > 0 {
		c.saldo += valueToDeposit
		return true
	}
	return false
}

func (c *ContaCorrente) Transfer(valueToTransfer float64, account *ContaCorrente) bool {
	if valueToTransfer > 0 && c.saldo >= valueToTransfer {
		return c.Withdraw(valueToTransfer) && account.Deposit(valueToTransfer)
	}
	return false
}

func (c *ContaCorrente) GetSaldo() float64 {
	return c.saldo
}
