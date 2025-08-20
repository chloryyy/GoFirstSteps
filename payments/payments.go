package payments

type PaymentMethod interface {
	Pay(usd int) int
	Cancel(id int)
}

type PaymentModule struct {
	//Как сохранять информацию об оплатах?

	paymentsInfo  map[int]PaymentInfo
	paymentMethod PaymentMethod
}

func NewPaymentModule(paymentMethod PaymentMethod) *PaymentModule {
	return &PaymentModule{
		paymentsInfo:  make(map[int]PaymentInfo),
		paymentMethod: paymentMethod,
	}
}

// Метод Pay()
// Принимает:
// 1. Описание проводимой оплаты
// 2. Сумма оплаты
// Возвращает:
// 1. ID проведенной операции
func (p PaymentModule) Pay(description string, usd int) int {
	// 1. Проводить оплату
	// 2. получать айди проведенной операции
	id := p.paymentMethod.Pay(usd)

	info := PaymentInfo{
		Description: description,
		Usd:         usd,
		Cancelled:   false,
	}
	// 3. сохранять инфо о проведенной операции
	// --описание операции
	// --сколько было потрачено
	// --операция отменненая или нет
	p.paymentsInfo[id] = info
	// 4. возвращать айди проведенной оплаты
	return id
}

// Метод Cancel()
// Принимает:
// 1. ID проведенной операции
// Возвращает:
// ничего
func (p *PaymentModule) Cancel(id int) {
	p.paymentMethod.Cancel(id)

	info, ok := p.paymentsInfo[id]
	if !ok {
		return
	}

	info.Cancelled = true

	p.paymentsInfo[id] = info
}

// Метод Info()
// Принимает:
// 1. ID проведенной операции
// Возвращает:
// информацию о проведенной операции
func (p *PaymentModule) Info(id int) PaymentInfo {
	info, ok := p.paymentsInfo[id]
	if !ok {
		return PaymentInfo{}
	}

	return info
}

// Метод Info()
// Принимает:
// ничего не принимает
// Возвращает:
// информацию о  всех проведенных операциях
func (p *PaymentModule) AllInfo() map[int]PaymentInfo {
	tempMap := make(map[int]PaymentInfo, len(p.paymentsInfo))

	for k, v := range p.paymentsInfo {
		tempMap[k] = v
	}
	return tempMap
}
