package operation

/**
 * Template used to execute default code next handler and SetNext
 */
type BaseStep struct {
	next TransactionHandler
}

// set next step to operation after current step
func (t *BaseStep) SetNext(next TransactionHandler) TransactionHandler {
	t.next = next
	return next
}
